# quantumultX-win · SingDesk

SingDesk 是以 NSH TSX 開發的 Windows sing-box 控制台，與 Quantumult X 官方無關。第一版連接已啟用 Clash API 的本機核心，啟動後預設離線。開發範圍見 [PLAN.md](PLAN.md)。

## 本機預覽

在 Windows x64 上使用 [NSH 0.9.0](https://github.com/longbridge/nsh/releases/tag/v0.9.0) 和 Node.js 24。保留 NSH 解壓縮後的完整目錄。從專案目錄開兩個 PowerShell 視窗，第一個執行：

~~~powershell
node demo.mjs
~~~

在第二個視窗啟動介面。請先將 NSH 的 bin 目錄加入 PATH，再執行：

~~~powershell
nsh run App.tsx
~~~

輸入連接埠 19097 及密鑰 demo。選取「串流 / 影音」，改選「香港 02」，重新整理後應維持選取。結束測試時在模擬伺服器視窗按 Ctrl+C。模擬資料只留在記憶體。

## 連接實際核心

只填入已設定在 127.0.0.1 的 Clash API 控制埠與密鑰。HTTP 或 SOCKS 代理埠無法用於控制。切換節點會立即影響該核心的策略，請先確認目標埠。其他相容 Clash API 的程式也可能回應。

## 開發檢查

~~~powershell
node --experimental-strip-types --test client.test.ts
nsh build App.tsx
~~~


## 驗證紀錄

使用 Windows x64、NSH 0.9.0、Node.js 24.22.3。三項單元測試、本機 HTTP 整合測試及 Windows 原生操作測試均通過。後兩者會自行啟停模擬伺服器，執行前請先關閉手動啟動的 demo。

~~~powershell
node smoke.mjs
node ui-smoke.mjs
~~~

原生測試以 1080 × 720 視窗驗證中文策略切換。尚未驗證真實 sing-box、極窄視窗或高 DPI。此版本不附代理核心，也不會安裝服務。

重新打包時請使用絕對輸出路徑。

~~~powershell
nsh package --target windows -o "$PWD\dist"
~~~
