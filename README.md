# QQFile
自动获取Cookie的Webview2程序demo

## 为什么会有这个仓库?
此demo本为实现QQ群文件下载编写，但是腾讯关闭了QQ群文件的HTTP API.  
尽管此程序无法实现下载功能，但是其中使用的一些技术值得保留下来.

## 这个程序实现了什么?
- [x] 基于网页获取Cookie的登录  
- [x] Gin API  
- [x] WebView2 图形化程序   
- [x] 异步 Gin Server  

## 技术栈
Go v1.23.10  
Gin v1.11.0  
[Go-Webview2](https://github.com/jchv/go-webview2) 0bcfea011047  
