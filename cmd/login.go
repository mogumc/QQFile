package cmd

import (
	"encoding/json"
	"log"
	"qqpan/global"
	"strings"

	"github.com/jchv/go-webview2"
)

func NewLogin(ready chan<- struct{}) {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     true,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "QQ群文件助手 - 请登录账户",
			Width:  1000,
			Height: 800,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		log.Fatalln("Failed to load webview.")
		close(ready)
	}
	defer cLogin(w, ready)

	w.SetSize(1000, 800, webview2.HintFixed)

	err := w.Bind("getCookies", func(data json.RawMessage) {
		if err := json.Unmarshal(data, &global.CookieData); err != nil {
			log.Printf("解析Cookie失败: %v", err)
			return
		}

		log.Println("========== 提取到Cookie ==========")
		log.Printf("p_skey: %s\n", global.CookieData.PSkey)
		log.Printf("skey: %s\n", global.CookieData.Skey)
		log.Printf("uin: %s\n", global.CookieData.Uin)
		log.Println("==================================")

		if global.CookieData.PSkey != "" && global.CookieData.Skey != "" && global.CookieData.Uin != "" {
			w.Destroy()
		}
	})

	if err != nil {
		log.Fatalf("绑定函数失败: %v", err)
	}

	injectJSScript(w)
	log.Println("打开QQ群登录页面，请完成登录操作...")
	w.Navigate("https://qun.qq.com/#/login")
	w.Run()
}

func injectJSScript(w webview2.WebView) {
	jsScript := `
		console.log('=== JS脚本注入成功 ===');

		window.removeEventListener('hashchange', checkUrlAndGetCookies);
		window.removeEventListener('load', checkUrlAndGetCookies);

		function checkUrlAndGetCookies() {
			const targetUrl = '#/member-manage/base-manage';
			const currentHash = window.location.hash;
			console.log('当前页面Hash:', currentHash);

			if (currentHash.includes(targetUrl)) {
				console.log('检测到目标页面，开始提取Cookie');
				const cookies = document.cookie.split('; ');
				const cookieMap = {};
				cookies.forEach(cookie => {
					const [key, value] = cookie.split('=');
					if (key) cookieMap[key.trim()] = value ? value.trim() : '';
				});

				const targetCookies = {
					p_skey: cookieMap['p_skey'] || '未获取到',
					skey: cookieMap['skey'] || '未获取到',
					uin: cookieMap['uin'] || '未获取到'
				};

				if (window.getCookies) {
					window.getCookies(targetCookies);
					console.log('Cookie提取完成！请查看程序日志');
				} else {
					console.log('Go函数未绑定，无法传递Cookie');
				}
			}
		}

		window.addEventListener('hashchange', checkUrlAndGetCookies);
		window.addEventListener('load', checkUrlAndGetCookies);

		checkUrlAndGetCookies();
	`
	jsScript = strings.ReplaceAll(jsScript, "\n", " ")
	jsScript = strings.ReplaceAll(jsScript, "\t", " ")
	jsScript = strings.TrimSpace(jsScript)

	w.Init(jsScript)
}

func cLogin(w webview2.WebView, ready chan<- struct{}) {
	w.Destroy()
	close(ready)
}
