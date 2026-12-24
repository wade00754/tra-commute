# 竹壢快線

後端使用 Go 1.26 標準函式庫，網頁內嵌於執行檔。可用 `DEMO=1 go run .` 在本機 8080 試跑。從舊版升級請同步更新 [Compose 健康檢查](docs/deployment.md)。

北新竹 ↔ 內壢通勤查詢。比較直接搭車、經北湖接車、新竹搭自強至中壢或桃園再轉乘等方案。

## Docker / 1Panel

**私網部署**　依照 [1Panel 與 Tailscale Serve 操作步驟](docs/deployment.md#私網部署) 建立編排、設定 TDX、查詢私網網址或更換連接埠。手機與電腦連上 Tailscale 後即可依權限存取。

[部署指南](docs/deployment.md) 包含私人 GHCR 登入、TDX 金鑰、反向代理與更新。首次發布成功後，下載 [docker-compose.yml](docker-compose.yml) 和 [.env.example](.env.example)，設定 .env 並登入 ghcr.io，再執行

```sh
docker compose pull
docker compose up -d
```

預設 http://127.0.0.1:18080 。推送 main 時 GitHub Actions 會先測試，再發布 linux/amd64 與 linux/arm64 的 latest、main 和提交識別碼標籤。版本標籤可用 v1.0.0 形式。發布不會自動改動 VPS。

## 從原始碼試跑

```sh
DEMO=1 docker compose -f compose.local.yaml up -d --build
```

此模式使用虛構班次。要查正式班表，請先填好 .env，再移除指令前的 DEMO=1 重新執行。切換到 GHCR 版本前執行 `docker compose -f compose.local.yaml down`。單元測試可執行 `go test ./...`。

## 計算範圍

- 台灣時間今天至七天後。TDX v3 DailyTrainTimetable/TrainDate 每日期在記憶體快取一小時，傍晚六點後另抓隔日。依資料供應狀況，可能缺少前一天始發、凌晨經過的列車。
- 以停靠順序組合區間、區間快、自強、普悠瑪、太魯閣。只要在北湖有足夠時間，就能接上北湖始發或途經的車。允許先反向搭車及越站折返。每個換車站最多使用一次。
- 依抵達時間、轉乘次數、較晚出發排序。卡片分鐘數從上車算到抵達，含換車等待。早到分鐘數與同一查詢時間後最快直達比較。
- 僅使用預定時間。無即時誤點、停駛、票務、月台、乘車限制或折返票價驗證。對號車與跨站折返請先確認車票適用範圍。
