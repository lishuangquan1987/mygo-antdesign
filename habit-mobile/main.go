// 小步打卡 —— 用来验证 ant-mobile 控件能力的手机应用。
//
//	go run ./habit-mobile
//
// 功能：内置学习 / 减肥 / 跑步 / 阅读 / 喝水 / 冥想六个主题；为任意主题记录
// 打卡时间、数值与备注；按每天 / 每周 / 每月设置提醒；以天 / 月 / 年曲线图
// 查看趋势；月历直接标出每天打了哪些卡，并可查看 / 补记 / 删除当日记录。
package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// version 由发布流水线注入。
var version = "dev"

func main() {
	log.Printf("小步打卡（habit-mobile）%s", version)
	mygo.App.SetLocale("zh-Hans")
	mygo.App.SetName("小步打卡")
	mygo.App.SetVersion(version)

	mygo.App.WhenReady(func() {
		path := ""
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && dir != "" {
			path = filepath.Join(dir, "xiaobu-habits.json")
		} else if base, err := os.UserConfigDir(); err == nil && base != "" {
			path = filepath.Join(base, "xiaobu-habit", "xiaobu-habits.json")
		}
		if path == "" {
			log.Printf("未找到用户数据目录，本次运行不保存记录")
		}
		app := NewHabitApp(path, time.Now, systemNotifier)
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "小步打卡",
			Width:   390,
			Height:  844,
			Content: ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// systemNotifier 在系统支持时发送原生通知；不支持时应用内提示条仍会显示。
func systemNotifier(title, body string) {
	if !mygo.NotificationsSupported() {
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body})
	if err := n.Show(); err != nil {
		log.Printf("发送系统通知失败: %v", err)
	}
}
