package dev.mygo

import android.app.AlarmManager
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import org.json.JSONArray
import org.json.JSONObject
import java.util.Calendar

/**
 * 「小步打卡」系统级后台提醒（Android）。
 *
 * Go 调用 sync(rules)：先用 AlarmManager.setExactAndAllowWhileIdle 为每条已开启
 * 的提醒安排下一次触发；到点由 HabitReminderReceiver 发通知并安排下一次。
 * 规则保存在 SharedPreferences，开机后由 HabitReminderBootReceiver 恢复。
 *
 * Android 12+ 若没有精确闹钟权限（SCHEDULE_EXACT_ALARM），退化到
 * setAndAllowWhileIdle（系统可能延迟）；权限流程由 Go 侧提示用户开启。
 */
class HabitReminderPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val ctx = PluginHost.context.applicationContext
        when (method) {
            "sync" -> {
                try {
                    val rules = args.optJSONArray("rules") ?: JSONArray()
                    val count = HabitReminders.sync(ctx, rules)
                    reply.success(JSONObject()
                        .put("scheduled", count)
                        .put("requests", count)
                        .put("rulesScheduled", count)
                        .put("complete", count == rules.length()))
                } catch (e: Exception) {
                    reply.failure(PluginFailure("SyncFailed", e.message ?: "sync failed"))
                }
            }
            "exactAllowed" -> {
                val am = ctx.getSystemService(Context.ALARM_SERVICE) as AlarmManager
                reply.success(JSONObject().put("allowed", HabitReminders.canExact(am)))
            }
            "openExactSettings" -> {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                    // 跳到本应用的「闹钟和提醒」授权页；返回应用后 Go 侧会重新检查。
                    val app = PluginHost.activity ?: ctx
                    val intent = Intent(android.provider.Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM)
                        .setData(android.net.Uri.parse("package:" + ctx.packageName))
                    if (app !is android.app.Activity) intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    app.startActivity(intent)
                }
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}

data class HabitRule(
    val id: String,
    val title: String,
    val body: String,
    val kind: String,
    val hour: Int,
    val minute: Int,
    val weekday: Int,
    val day: Int,
)

object HabitReminders {
    const val ACTION_FIRE = "dev.mygo.habitreminders.FIRE"
    const val EXTRA_ID = "id"
    private const val PREFS = "habit_reminders_rules"
    private const val KEY = "rules"
    private const val CHANNEL = "habit_reminders"

    fun canExact(am: AlarmManager): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.S || am.canScheduleExactAlarms()

    /**
     * 每条规则的 Intent data URI：PendingIntent 匹配看 requestCode +
     * Intent.filterEquals（action / data / component …），用完整规则 ID 组成
     * data，任意两个 ID 即使 String.hashCode() 相同也不会共用 PendingIntent。
     * 只用 hashCode 时后一条会覆盖前一条闹钟，取消 / 重排互相波及。
     */
    private fun ruleUri(id: String): Uri =
        Uri.Builder().scheme("mygo-habit").authority("reminder").appendPath(id).build()

    /** 用 rules 替换全部提醒；返回实际排入的闹钟数量。 */
    @Synchronized
    fun sync(context: Context, arr: JSONArray): Int {
        val ctx = context.applicationContext
        val old = loadRules(ctx)
        val fresh = LinkedHashMap<String, HabitRule>()
        for (i in 0 until arr.length()) {
            val o = arr.optJSONObject(i) ?: continue
            if (!o.optBoolean("enabled", true)) continue
            val id = o.optString("id", "").trim()
            if (id.isEmpty()) continue
            val kind = o.optString("kind", "daily")
            if (kind != "daily" && kind != "weekly" && kind != "monthly") continue
            val hour = o.optInt("hour", -1)
            val minute = o.optInt("minute", -1)
            if (hour !in 0..23 || minute !in 0..59) continue
            val weekday = o.optInt("weekday", 0)
            val day = o.optInt("day", 1)
            if (kind == "weekly" && weekday !in 0..6) continue
            if (kind == "monthly" && day !in 1..31) continue
            fresh[id] = HabitRule(
                id = id,
                title = o.optString("title", "小步打卡"),
                body = o.optString("body", ""),
                kind = kind,
                hour = hour,
                minute = minute,
                weekday = weekday,
                day = day,
            )
        }
        val ids = HashSet<String>()
        ids.addAll(old.keys)
        ids.addAll(fresh.keys)
        for (id in ids) cancelAlarm(ctx, id)
        saveRules(ctx, fresh)
        var count = 0
        for (r in fresh.values) if (scheduleNext(ctx, r)) count++
        return count
    }

    fun loadRules(context: Context): Map<String, HabitRule> {
        val raw = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE).getString(KEY, "[]") ?: "[]"
        val out = LinkedHashMap<String, HabitRule>()
        try {
            val arr = JSONArray(raw)
            for (i in 0 until arr.length()) {
                val o = arr.optJSONObject(i) ?: continue
                val id = o.optString("id", "").trim()
                if (id.isEmpty()) continue
                // 与 sync 相同的字段校验：坏数据 / 旧版本缺字段时跳过，不能当成
                // 「每天 00:00」误排或到点误发。
                val kind = o.optString("kind", "")
                val hour = o.optInt("hour", -1)
                val minute = o.optInt("minute", -1)
                val weekday = o.optInt("weekday", 0)
                val day = o.optInt("day", 1)
                if (kind != "daily" && kind != "weekly" && kind != "monthly") continue
                if (hour !in 0..23 || minute !in 0..59) continue
                if (kind == "weekly" && weekday !in 0..6) continue
                if (kind == "monthly" && day !in 1..31) continue
                out[id] = HabitRule(
                    id = id,
                    title = o.optString("title", "小步打卡"),
                    body = o.optString("body", ""),
                    kind = kind,
                    hour = hour,
                    minute = minute,
                    weekday = weekday,
                    day = day,
                )
            }
        } catch (_: Exception) {
            // 坏数据当作没有规则；下次 sync 会重写。
        }
        return out
    }

    private fun saveRules(context: Context, rules: Map<String, HabitRule>) {
        val arr = JSONArray()
        for (r in rules.values) {
            arr.put(JSONObject()
                .put("id", r.id).put("title", r.title).put("body", r.body)
                .put("kind", r.kind).put("hour", r.hour).put("minute", r.minute)
                .put("weekday", r.weekday).put("day", r.day))
        }
        context.getSharedPreferences(PREFS, Context.MODE_PRIVATE).edit().putString(KEY, arr.toString()).commit()
    }

    private fun baseIntent(ctx: Context, id: String): Intent =
        Intent(ctx, HabitReminderReceiver::class.java).setAction(ACTION_FIRE).setData(ruleUri(id))

    /**
     * 升级前（data URI 之前）排下的闹钟：identity 只有 requestCode=id.hashCode() +
     * action + receiver。PendingIntent 匹配包含 data，新 identity 找不到也取消不了
     * 这些旧闹钟，所以升级后首次 sync / reschedule 必须按旧 identity 额外清理一次，
     * 否则旧规则遗留的闹钟会在新时间之外再响一次（或对已删除规则空响）。
     */
    private fun legacyPending(ctx: Context, id: String): PendingIntent? {
        val intent = Intent(ctx, HabitReminderReceiver::class.java).setAction(ACTION_FIRE)
        return PendingIntent.getBroadcast(
            ctx, id.hashCode(), intent,
            PendingIntent.FLAG_NO_CREATE or PendingIntent.FLAG_IMMUTABLE,
        )
    }

    private fun cancelLegacyAlarm(ctx: Context, id: String) {
        try {
            val pi = legacyPending(ctx, id) ?: return
            val am = ctx.getSystemService(Context.ALARM_SERVICE) as AlarmManager
            am.cancel(pi)
            pi.cancel()
        } catch (_: Exception) {
        }
    }

    private fun pending(ctx: Context, id: String, extra: Boolean): PendingIntent? {
        val intent = baseIntent(ctx, id)
        if (extra) intent.putExtra(EXTRA_ID, id)
        val flags = if (extra) PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        else PendingIntent.FLAG_NO_CREATE or PendingIntent.FLAG_IMMUTABLE
        return PendingIntent.getBroadcast(ctx, id.hashCode(), intent, flags)
    }

    private fun cancelAlarm(ctx: Context, id: String) {
        try {
            val pi = pending(ctx, id, false)
            if (pi != null) {
                val am = ctx.getSystemService(Context.ALARM_SERVICE) as AlarmManager
                am.cancel(pi)
                pi.cancel()
            }
        } catch (_: Exception) {
        }
        cancelLegacyAlarm(ctx, id)
    }

    /** 为一条规则安排下一次触发；成功返回 true。 */
    fun scheduleNext(ctx: Context, rule: HabitRule): Boolean {
        val at = nextTrigger(rule, System.currentTimeMillis())
        if (at <= 0L) return false
        // 开机 / 换时区触发 rescheduleAll，或升级后首次 sync 前先排新闹钟时，
        // 也把旧版无 data URI 的同 ID 闹钟清掉（找不到时为空操作）。
        cancelLegacyAlarm(ctx, rule.id)
        val pi = pending(ctx, rule.id, true) ?: return false
        val am = ctx.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        return try {
            if (canExact(am)) am.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pi)
            else am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pi)
            true
        } catch (_: SecurityException) {
            // 精确闹钟权限刚被收回：退化为非精确，仍会在后台送达（可能延迟）。
            try {
                am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pi)
                true
            } catch (_: Exception) {
                false
            }
        } catch (_: Exception) {
            false
        }
    }

    fun rescheduleAll(ctx: Context) {
        for (r in loadRules(ctx).values) {
            try {
                scheduleNext(ctx, r)
            } catch (_: Exception) {
                // 单条失败不阻止其它提醒恢复。
            }
        }
    }

    /**
     * 与 Go 的 NextReminderAt 同一套重复规则；到点重排要求严格晚于 now
     * （t <= now 跳过），避免同一分钟再次排程。Go 的预览允许恰为当前整分钟。
     *
     * 夏令时：春跳当天不存在的墙上时间（如 America/New_York 02:30）会被
     * Java Calendar 规范化成别的钟点（Java 21 实测 2027-03-14 02:30 → 03:30）；
     * 校验 HOUR_OF_DAY / MINUTE 仍等于规则值，不相等则跳过该日，与 Go
     * NextReminderAt 跳过同一候选保持一致。秋回重复小时 Java Calendar 取较晚的
     * 标准时偏移（Go time.Date 取较早的夏令时偏移）：两侧墙上时间标签相同，
     * 原生触发可能比应用内晚 1 小时（Windows 上按 Java 21 静态核对，未在
     * Android 设备 / 模拟器实测春跳与秋回）。
     */
    fun nextTrigger(rule: HabitRule, nowMillis: Long): Long {
        if (rule.hour !in 0..23 || rule.minute !in 0..59) return 0L
        val kind = rule.kind
        if (kind != "daily" && kind != "weekly" && kind != "monthly") return 0L
        for (offset in 0..400) {
            val c = Calendar.getInstance()
            c.timeInMillis = nowMillis
            c.add(Calendar.DAY_OF_YEAR, offset)
            c.set(Calendar.HOUR_OF_DAY, rule.hour)
            c.set(Calendar.MINUTE, rule.minute)
            c.set(Calendar.SECOND, 0)
            c.set(Calendar.MILLISECOND, 0)
            val t = c.timeInMillis
            // 春跳不存在的本地时间被 Calendar 规范化：不能把 03:30 当成 02:30 排程。
            if (c.get(Calendar.HOUR_OF_DAY) != rule.hour || c.get(Calendar.MINUTE) != rule.minute) continue
            if (t <= nowMillis) continue
            val matches = when (kind) {
                "weekly" -> calendarWeekday(c) == Math.floorMod(rule.weekday, 7)
                "monthly" -> c.get(Calendar.DAY_OF_MONTH) ==
                    minOf(rule.day, c.getActualMaximum(Calendar.DAY_OF_MONTH))
                else -> true
            }
            if (matches) return t
        }
        return 0L
    }

    /** Java Calendar 的星期（周日=1…周六=7）→ 应用约定（周一=0…周日=6）。 */
    private fun calendarWeekday(c: Calendar): Int = (c.get(Calendar.DAY_OF_WEEK) + 5) % 7

    fun showNotification(ctx: Context, rule: HabitRule) {
        val nm = ctx.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        if (!nm.areNotificationsEnabled()) return
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && nm.getNotificationChannel(CHANNEL) == null) {
            val ch = NotificationChannel(CHANNEL, "打卡提醒", NotificationManager.IMPORTANCE_HIGH)
            ch.description = "小步打卡的主题提醒（系统后台定时）"
            nm.createNotificationChannel(ch)
        }
        val launch = ctx.packageManager.getLaunchIntentForPackage(ctx.packageName)
            ?: Intent(ctx, MyGoActivity::class.java)
        launch.addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_NEW_TASK)
        // 点击通知只需打开应用（不带规则数据）：固定 requestCode 共用一个
        // PendingIntent，不再依赖可能碰撞的 id.hashCode()。
        val pi = PendingIntent.getActivity(
            ctx, 0, launch,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        @Suppress("DEPRECATION")
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) Notification.Builder(ctx, CHANNEL)
        else Notification.Builder(ctx)
        builder
            .setSmallIcon(ctx.applicationInfo.icon)
            .setContentTitle(rule.title)
            .setContentText(rule.body)
            .setStyle(Notification.BigTextStyle().bigText(rule.body))
            .setAutoCancel(true)
            .setContentIntent(pi)
        try {
            // 通知以规则 ID 作为 tag（id 固定 0）：NotificationManager 的身份是
            // (tag, id)，不再用可能碰撞的 String.hashCode() 当通知 ID 互相覆盖。
            nm.notify(rule.id, 0, builder.build())
        } catch (_: SecurityException) {
            // 通知权限被系统收回：跳过本次展示，权限恢复后下一次会正常送达。
        }
    }
}

/** 到点：发系统通知并安排该规则的下一次。 */
class HabitReminderReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != HabitReminders.ACTION_FIRE) return
        val id = intent.getStringExtra(HabitReminders.EXTRA_ID) ?: return
        val app = context.applicationContext
        val rule = HabitReminders.loadRules(app)[id] ?: return
        try {
            HabitReminders.showNotification(app, rule)
        } catch (e: Exception) {
            // 通知构建 / 渠道 / 图标等异常不能中断后续闹钟链。
            android.util.Log.w("HabitReminders", "show notification failed: ${e.message}")
        } finally {
            try {
                HabitReminders.scheduleNext(app, rule)
            } catch (e: Exception) {
                android.util.Log.w("HabitReminders", "reschedule failed: ${e.message}")
            }
        }
    }
}

/** 开机 / 应用更新 / 系统时间或时区变更后恢复系统闹钟。 */
class HabitReminderBootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action == Intent.ACTION_BOOT_COMPLETED ||
            intent.action == Intent.ACTION_MY_PACKAGE_REPLACED ||
            intent.action == Intent.ACTION_TIME_CHANGED ||
            intent.action == Intent.ACTION_TIMEZONE_CHANGED
        ) {
            HabitReminders.rescheduleAll(context.applicationContext)
        }
    }
}
