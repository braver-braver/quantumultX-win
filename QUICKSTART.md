# SingDesk Windows x64

解壓縮整個資料夾。保留 SingDesk.exe 旁的 nsh 子目錄。這份測試版沒有附帶 sing-box 核心或安裝服務。

## 連接已有核心

開啟 SingDesk.exe，填入本機 Clash API 控制埠和密鑰。請確認連線目標，切換策略會立即影響該核心。

## 用測試設定體驗

使用支援 Clash API 的 [sing-box Windows x64](https://github.com/SagerNet/sing-box/releases/tag/v1.14.9)。將 sing-box.exe 複製到 SingDesk.exe 旁，在此資料夾開啟 PowerShell。先確認 19097 埠沒有使用中。

~~~powershell
.\singdesk-core.exe -core .\sing-box.exe -config .\testdata\loopback.json -ui .\SingDesk.exe
~~~

輸入控制埠 19097 和密鑰 demo，選擇「串流 / 影音」，再選「香港 02」。範例節點都是直連別名，不會建立代理入站。關閉視窗後，這次啟動的核心會一起退出。

## 讓核心在視窗關閉後繼續運作

先結束上一個範例。在第一個 PowerShell 視窗啟動控制程序。

~~~powershell
.\singdesk-core.exe serve -core .\sing-box.exe -config .\testdata\loopback.json
~~~

在相同資料夾的第二個 PowerShell 視窗執行以下指令。

~~~powershell
.\singdesk-core.exe ctl start
.\singdesk-core.exe ctl status
.\SingDesk.exe
~~~

關閉 GUI 後，執行下列指令停止核心，再到第一個視窗按 Ctrl+C 結束控制程序。

~~~powershell
.\singdesk-core.exe ctl stop
~~~

只使用信任的核心及設定。此版本沒有系統代理回復功能，請勿用於接管系統代理或 TUN。
