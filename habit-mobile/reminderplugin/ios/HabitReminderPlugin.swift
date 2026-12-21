import Foundation
import UserNotifications

/// 「小步打卡」系统级后台提醒（iOS）。
///
/// Go 调用 sync(rules)：移除本应用之前排入的本地通知，再为每条已开启的提醒
/// 添加 UNNotificationRequest。每天 / 每周使用重复的 UNCalendarNotificationTrigger；
/// 每月 1–28 日可重复，29–31 日按「当月没有该日则落在月末」为未来 12 个月逐条排入。
/// 通知由系统在应用关闭 / 后台时送达，不依赖应用进程运行。
final class HabitReminderPlugin: MyGoPlugin {
    private let center = UNUserNotificationCenter.current()
    private let prefix = "habit.reminder."

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        switch method {
        case "sync":
            let rules = args["rules"] as? [[String: Any]] ?? []
            sync(rules: rules, reply: reply)
        case "exactAllowed":
            // iOS 的本地通知不需要精确闹钟特殊权限（由通知授权控制）。
            reply(.success(["allowed": true]))
        case "openExactSettings":
            reply(.success(nil))
        default:
            reply(.failure(PluginFailure("NoMethod", method)))
        }
    }

    private func intValue(_ any: Any?, _ fallback: Int = 0) -> Int {
        if let n = any as? NSNumber { return n.intValue }
        if let i = any as? Int { return i }
        if let d = any as? Double { return Int(d) }
        return fallback
    }

    private func sync(rules: [[String: Any]], reply: @escaping PluginReply) {
        let now = Date()
        let cal = Calendar.current
        var requests: [UNNotificationRequest] = []
        var scheduledRules = 0
        var omitted = false

        for raw in rules {
            let enabled = (raw["enabled"] as? Bool) ?? ((raw["enabled"] as? NSNumber)?.boolValue ?? true)
            if !enabled { continue }
            let id = (raw["id"] as? String ?? "").trimmingCharacters(in: .whitespacesAndNewlines)
            if id.isEmpty { continue }
            let kind = raw["kind"] as? String ?? "daily"
            let hour = intValue(raw["hour"], -1)
            let minute = intValue(raw["minute"], -1)
            if hour < 0 || hour > 23 || minute < 0 || minute > 59 { continue }
            let title = raw["title"] as? String ?? "小步打卡"
            let body = raw["body"] as? String ?? ""
            let content = UNMutableNotificationContent()
            content.title = title
            content.body = body
            content.sound = .default
            let base = prefix + id
            let before = requests.count

            switch kind {
            case "daily":
                if requests.count >= 60 {
                    omitted = true
                    break
                }
                var comps = DateComponents()
                comps.hour = hour
                comps.minute = minute
                comps.second = 0
                let trigger = UNCalendarNotificationTrigger(dateMatching: comps, repeats: true)
                requests.append(UNNotificationRequest(identifier: base + ".daily", content: content, trigger: trigger))
            case "weekly":
                if requests.count >= 60 {
                    omitted = true
                    break
                }
                let weekday = intValue(raw["weekday"], 0)
                var comps = DateComponents()
                // Go：周一=0…周日=6；Apple：周日=1…周六=7。
                let w = ((weekday % 7) + 7) % 7
                comps.weekday = ((w + 1) % 7) + 1
                comps.hour = hour
                comps.minute = minute
                comps.second = 0
                let trigger = UNCalendarNotificationTrigger(dateMatching: comps, repeats: true)
                requests.append(UNNotificationRequest(identifier: base + ".weekly", content: content, trigger: trigger))
            case "monthly":
                let day = max(1, intValue(raw["day"], 1))
                if day <= 28 {
                    if requests.count >= 60 {
                        omitted = true
                        break
                    }
                    var comps = DateComponents()
                    comps.day = day
                    comps.hour = hour
                    comps.minute = minute
                    comps.second = 0
                    let trigger = UNCalendarNotificationTrigger(dateMatching: comps, repeats: true)
                    requests.append(UNNotificationRequest(identifier: base + ".monthly", content: content, trigger: trigger))
                } else {
                    // 月末钳制：29–31 日逐个排入未来 12 个月里实际存在的「月末」日期。
                    let startComps = cal.dateComponents([.year, .month], from: now)
                    guard let monthStart = cal.date(from: startComps) else { continue }
                    for k in 0..<12 {
                        if requests.count >= 60 {
                            omitted = true
                            break
                        }
                        guard let monthDate = cal.date(byAdding: .month, value: k, to: monthStart),
                              let range = cal.range(of: .day, in: .month, for: monthDate) else { continue }
                        let clamped = min(day, range.count)
                        let y = cal.component(.year, from: monthDate)
                        let m = cal.component(.month, from: monthDate)
                        var comps = DateComponents()
                        comps.year = y
                        comps.month = m
                        comps.day = clamped
                        comps.hour = hour
                        comps.minute = minute
                        comps.second = 0
                        guard let fire = cal.date(from: comps), fire > now else { continue }
                        let trigger = UNCalendarNotificationTrigger(dateMatching: comps, repeats: false)
                        requests.append(UNNotificationRequest(identifier: base + ".m\(y)-\(m)", content: content, trigger: trigger))
                    }
                }
            default:
                continue
            }
            if requests.count > before { scheduledRules += 1 }
        }
        let scheduledRuleCount = scheduledRules
        let allScheduled = !omitted && scheduledRuleCount == rules.count
        let totalRequests = requests.count

        // 先移除本应用之前排入的通知，再添加新的；期间有失败则整体回复失败。
        center.getPendingNotificationRequests { [weak self] pending in
            guard let self else { return }
            let ours = pending.map { $0.identifier }.filter { $0.hasPrefix(self.prefix) }
            self.center.removePendingNotificationRequests(withIdentifiers: ours)
            if requests.isEmpty {
                let payload: [String: Any] = ["scheduled": 0, "requests": 0,
                                              "rulesScheduled": scheduledRuleCount,
                                              "complete": allScheduled]
                DispatchQueue.main.async {
                    reply(.success(payload))
                }
                return
            }
            let group = DispatchGroup()
            let lock = NSLock()
            var errors: [String] = []
            for request in requests {
                group.enter()
                self.center.add(request) { error in
                    if let error = error {
                        lock.lock()
                        errors.append(error.localizedDescription)
                        lock.unlock()
                    }
                    group.leave()
                }
            }
            group.notify(queue: .main) {
                if !errors.isEmpty {
                    reply(.failure(PluginFailure("ScheduleFailed", errors.joined(separator: "; "))))
                } else {
                    let payload: [String: Any] = ["scheduled": totalRequests,
                                                  "requests": totalRequests,
                                                  "rulesScheduled": scheduledRuleCount,
                                                  "complete": allScheduled]
                    reply(.success(payload))
                }
            }
        }
    }
}
