# quantumultX-win · SingDesk

SingDesk 是以 NSH TSX 開發的 Windows sing-box 控制台，與 Quantumult X 官方無關。可連接既有的本機 Clash API，也可用 Go 啟動器一起啟動核心與視窗。介面預設離線。開發範圍見 [PLAN.md](PLAN.md)。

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

原生測試以 1080 × 720 視窗驗證中文策略切換。另以 sing-box 1.14.9 實測切換及回讀。極窄視窗和高 DPI 尚未驗證。此版本不附代理核心，也不會安裝服務。

重新打包時請使用絕對輸出路徑。

~~~powershell
nsh package --target windows -o "$PWD\dist"
~~~

## 讓核心跟著視窗啟停

需要 Go 1.25 以上及支援 Clash API 的 sing-box.exe。先依上方指令打包 Windows 介面，並將 sing-box.exe 放在 PATH。以下範例只開啟本機控制埠，不包含代理入站或 TUN。

~~~powershell
$env:SING_BOX = (Get-Command sing-box.exe).Source
go build -o .\dist\singdesk-core.exe ./cmd/singdesk-core
.\dist\singdesk-core.exe -core $env:SING_BOX -config .\testdata\loopback.json -ui .\dist\SingDesk\SingDesk.exe
~~~

輸入控制埠 19097 和密鑰 demo 連線。範例的日本與香港節點都是 direct 別名，僅用於測試。關閉視窗會停止本次啟動的核心。核心意外退出也會結束這次開啟的視窗。其他已執行的核心不受管理。

啟動器先讀取設定快照，再以同一份內容執行 sing-box check 和 run。相對路徑以設定檔所在目錄為準。加上 -check 只驗證設定。省略 -ui 時，按 Ctrl+C 或關閉標準輸入即可停止。診斷訊息與核心日誌輸出至標準錯誤。

只使用可信任的設定檔。啟動器會執行設定中指定的網路行為。Windows 啟動器在建立子程序前先加入獨立 Job Object。即使啟動器遭強制終止，Windows 也會結束該工作階段的核心和視窗。若無法加入 Job Object，啟動器會在啟動核心前報錯。停止程序不會自動還原系統代理。請勿用這個啟動器接管系統代理或 TUN。

### 指定備用設定

只有明確指定 -fallback，且 sing-box check 以非零狀態結束時，才會再檢查一次備用設定。下方範例故意使用含未知 outbound 的主設定，預期會先看到核心的錯誤訊息，再啟動本機測試設定。

~~~powershell
.\dist\singdesk-core.exe -core $env:SING_BOX -config .\testdata\invalid.json -fallback .\testdata\loopback.json -ui .\dist\SingDesk\SingDesk.exe
~~~

兩份檔案都不會被覆寫。相對路徑以實際選用的檔案目錄為準。主檔讀取失敗、檢查逾時、啟動後發生錯誤或備用設定無效時，啟動器直接報錯。-check 與 -fallback 不能同時使用。

### 真實核心驗證

先關閉 demo 和範例視窗，確保本機 19097 埠可用。沿用上面的 SING_BOX 環境變數和已編譯的啟動器。

~~~powershell
go test -count=1 ./...
go vet ./...
node core-smoke.mjs .\dist\singdesk-core.exe $env:SING_BOX
~~~

未指定 SING_BOX 時，Go 測試會跳過依賴真實核心的案例。端對端測試會從 Windows 視窗切換節點，以獨立 API 請求確認結果，最後檢查控制埠是否已釋放。

## Windows 背景控制

先完成前面的 Go 建置並設定 SING_BOX。使用一般權限，在第一個 PowerShell 視窗啟動控制程序。

~~~powershell
.\dist\singdesk-core.exe serve -core $env:SING_BOX -config .\testdata\loopback.json
~~~

控制程序先驗證設定並等待指令。第二個視窗使用同一個 Windows 帳號執行以下命令。

~~~powershell
.\dist\singdesk-core.exe ctl status
.\dist\singdesk-core.exe ctl start
~~~

啟動 SingDesk.exe 後連線至 19097，密鑰為 demo。關閉獨立啟動的 GUI 不影響背景程序。用下列指令停止核心，再到第一個視窗按 Ctrl+C 結束控制程序。

~~~powershell
.\dist\singdesk-core.exe ctl stop
~~~

- 每個使用者以 SID 區分本機 Named Pipe。只接受 status、start、stop，不接受新的執行檔路徑、設定或命令列。
- 回應是單行 JSON。running 表示子程序已建立，Clash API 可能仍在初始化。failed 表示偵測到非預期退出或無法啟動。重複 start 不會另開核心。
- 每次啟動使用控制程序啟動時驗證的設定快照。變更設定後需重新啟動控制程序。
- service 子命令提供 Windows SCM 進入點，服務名稱為 SingDeskCore。它需要絕對路徑和明確的控制者 SID。尚無服務安裝器，請使用 serve 模式。請勿將使用者可修改的核心、設定或資源目錄交給高權限服務。

CI 使用獨立 Windows 執行環境驗證控制指令。測試套件會啟停範例核心，請勿在已有控制程序或 19097 埠正被使用時執行。
