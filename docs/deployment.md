# VPS 與 1Panel 部署

**從舊版升級**　請先更新 docker-compose.yml 或 1Panel 編排的 healthcheck，再拉取新版映像。Go 映像使用 /app/tra-commute healthcheck，舊版檢查會失敗。保留原本的環境變數與連接埠。

## 使用 GitHub Container Registry

先確認 GitHub Actions 的 Docker publish 工作成功，且套件已出現。私人套件需要有讀取權限的 GitHub 帳號和具 read:packages 的 personal access token (classic)。在 VPS 執行以下指令，密碼提示時貼上 token。不要將 token 寫進 Compose 或 Git。

```sh
docker login ghcr.io -u wade00754
```

從儲存庫下載 docker-compose.yml 和 .env.example 到同一目錄，依下方說明建立 .env，再執行 docker compose pull 和 docker compose up -d。健康檢查只檢查 HTTP 服務，正式班表需另外測試。

## 1Panel

在容器的映像倉庫新增 ghcr.io，私人映像請使用上述帳號和 token。新增編排，貼上 [docker-compose.yml](../docker-compose.yml)。在編排環境變數設定 TDX_CLIENT_ID、TDX_CLIENT_SECRET 及 DEMO=0。若版本不支援編排變數，請從 VPS 命令列使用 .env。金鑰只交給後端，請保護編排管理權限。

網站反向代理指向 http://127.0.0.1:18080，啟用 HTTPS 與存取驗證。若 OpenResty 使用獨立容器網路，將兩個服務接到同一個 Docker network，再代理到 http://tra-commute:8080。請勿直接公開容器連接埠。

## 更新與回復

```sh
docker compose pull
docker compose up -d
docker compose ps
```

1Panel 可重新拉取映像後重建編排。若要回復到指定版本，把 latest 改成 GHCR 上已有的 sha-xxxxxxx 標籤再執行更新。服務不需要資料庫，重新啟動會清除班表快取。

## 使用交通部 TDX 台鐵班表

到 https://tdx.transportdata.tw/ 申請會員，在會員中心建立可讀取基礎服務台鐵 v3 的 API 金鑰，確認方案額度。首次設定執行

```sh
cp .env.example .env
chmod 600 .env
nano .env
```

填入 TDX_CLIENT_ID 與 TDX_CLIENT_SECRET，保留 DEMO=0。不要將 .env 上傳至版本庫。執行

```sh
docker compose pull
docker compose up -d
docker compose ps
docker compose exec -T tra-commute /app/tra-commute check-tdx
```

最後一行用正式金鑰直接驗證當天班表能下載和解析。重新整理頁面確認示範警語消失，再與台鐵官網核對車次。開發測試環境沒有正式金鑰，尚未驗證正式 API。若失敗，執行 `docker compose logs --tail 30`。401 或 403 檢查金鑰與服務權限，429 檢查額度，班表格式錯誤時檢查 tdx.go 的 parse 欄位是否與 TDX 回傳一致。失敗不會改用假班次。

預設只監聽 VPS 本機 18080。手機外出使用時，可透過私人 VPN 或在同一台主機設定 Caddy 專屬子網域，建議加上存取驗證以保護 API 額度。將網域 DNS 指向 VPS，開放 80 和 443，使用 `caddy hash-password` 產生密碼雜湊，替換以下網域與 HASH。

```caddy
rail.example.com {
    basic_auth {
        rider HASH
    }
    reverse_proxy 127.0.0.1:18080
}
```

停止服務用 `docker compose down`。單元測試用 `go test ./...`。

