# 竹壢快線

後端使用 Go 1.26 標準函式庫，網頁內嵌於執行檔。可用 `DEMO=1 go run .` 在本機 8080 試跑。從舊版升級請同步更新 [Compose 健康檢查](docs/deployment.md)。

北新竹 ↔ 內壢通勤查詢。比較直達、沿線轉搭區間快，以及經新竹或桃園折返等方案。

## Docker / 1Panel

**私網部署**　依照 [1Panel 與 Tailscale Serve 操作步驟](docs/deployment.md#私網部署) 建立編排、設定 TDX、查詢私網網址或更換連接埠。手機與電腦連上 Tailscale 後即可依權限存取。

[部署指南](docs/deployment.md) 包含私人 GHCR 登入、TDX 金鑰、反向代理與更新。首次發布成功後，下載 [docker-compose.yml](docker-compose.yml) 和 [.env.example](.env.example)，設定 .env 並登入 ghcr.io，再執行

```sh
docker compose pull
docker compose up -d
```

預設 http://127.0.0.1:8082 。推送 main 時 GitHub Actions 會先測試，再發布 linux/amd64 與 linux/arm64 的 latest、main 和提交識別碼標籤。版本標籤可用 v1.0.0 形式。發布不會自動改動 VPS。

## 從原始碼試跑

```sh
DEMO=1 docker compose -f compose.local.yaml up -d --build
```

此模式使用虛構班次。要查正式班表，請先填好 .env，再移除指令前的 DEMO=1 重新執行。切換到 GHCR 版本前執行 `docker compose -f compose.local.yaml down`。單元測試可執行 `go test ./...`。

## 計算範圍

- 台灣時間今天至七天後，搜尋指定時間起六小時內抵達的行程。TDX v3 DailyTrainTimetable/TrainDate 每次取得整天班表，每個乘車日期首次查詢成功後快取至該日結束。Compose 會保存至磁碟，提前下載的班表不會自動反映後續改點。搜尋範圍碰到午夜才另取隔日，縮短同日搜尋範圍不會減少 TDX 請求。可能缺少前一天始發、凌晨經過的列車。
- 以停靠順序組合區間、區間快、自強、新自強（EMU3000）、普悠瑪、太魯閣。比較竹北、新豐、湖口、北湖、新富、富岡、楊梅、埔心、中壢換車及新竹、桃園折返，最多轉乘三次。
- 若另一行程能同時或更晚出發、同時或更早抵達且轉乘次數相同或更少，只保留較佳的一筆。三項相同時合併顯示。原車直達比換車慢時，仍可比較省時和免換車兩種選擇。直達最多顯示三班。
- 依抵達時間、轉乘次數、較晚出發排序。卡片分鐘數從上車算到抵達，含換車等待。早到分鐘數與同一查詢時間後最快直達比較。
- 展開行程可查看每班列車全程的起訖站。若首段為區間車或區間快，且能先從北新竹到新竹、或從內壢到桃園換搭同一班車，結果上方會另列「前一站搶位」。每個行程選符合轉乘時間且最晚出發的反向車，含折返最多轉乘三次，不保證有座位。
- 僅使用預定時間。無即時誤點、停駛、票務、月台、乘車限制或折返票價驗證。對號車與跨站折返請先確認車票適用範圍。
