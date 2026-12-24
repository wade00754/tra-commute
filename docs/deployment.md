# VPS 與 1Panel 部署

**從舊版升級**　請先更新 docker-compose.yml 或 1Panel 編排的 healthcheck，再拉取新版映像。Go 映像使用 /app/tra-commute healthcheck，舊版檢查會失敗。保留原本的環境變數與連接埠。

## 私網部署

目前沿用 pikpak-rss-manager 的方式，由 1Panel 管理 Docker Compose，VPS 上的 Tailscale Serve 負責私網 HTTPS。**忘記網址時**，在 VPS 的 SSH 或 1Panel 主機終端執行 `sudo tailscale serve status`，找到指向 `http://127.0.0.1:8082` 的那一組，複製上方的 HTTPS 網址（含埠號）。

### 1. 在 1Panel 建立編排

1. 確認 GitHub Actions 的 Docker publish 成功。若是私人映像，在「容器 → 倉庫」確認已有可讀取此套件的 `ghcr.io` 帳號，權限見下方 GHCR 說明。
2. 進入「容器 → 編排 → 建立」，來源選「編輯」，名稱填 `tra-commute`，貼上專案的 [docker-compose.yml](../docker-compose.yml)。已有同名編排時直接編輯。
3. 在「環境變數」貼上下列三行，填入 TDX 會員中心的實際值。金鑰只放在編排環境變數，勿寫入 YAML 或提交到 Git。

```dotenv
DEMO=0
TDX_CLIENT_ID=
TDX_CLIENT_SECRET=
```

4. 儲存並確認容器已啟動。日後修改變數後，請套用變更並重建容器，單純重新啟動不會載入新值。
5. 在 **VPS 主機**執行以下兩項檢查。第一項應回傳 `{"ok":true}`，第二項應列出當天可搭乘路段筆數。只有第二項會實際向 TDX 取資料。

```sh
curl -fsS http://127.0.0.1:8082/health
sudo docker exec tra-commute-tra-commute-1 /app/tra-commute check-tdx
```

若容器名稱不同，以「容器 → 容器」顯示的名稱為準。這次 1Panel 的編排目錄為 `/opt/1panel/docker/compose/tra-commute`。

### 2. 在 VPS 設定 Tailscale Serve

確認 VPS 已連上自己的 tailnet。先看現有代理和監聽位址，避免覆蓋其他服務。初次設定時，`127.0.0.1:8082` 應由上一步的容器使用。

```sh
sudo tailscale serve status
sudo ss -lnt 'sport = :8082'
```

若已有相同代理，直接進行驗證。若尚未使用這個 Serve 埠，執行以下指令。首次使用 HTTPS 時依 Tailscale 提示啟用憑證。

```sh
sudo tailscale serve --bg --https=8082 http://127.0.0.1:8082
sudo tailscale serve status
sudo tailscale funnel status
sudo ss -lnt 'sport = :8082'
```

`--bg` 讓代理在背景執行，主機重開後會恢復。確認此入口顯示 **tailnet only**，且只監聽本機回環與 Tailscale 介面。若看到 `0.0.0.0:8082` 或 `[::]:8082`，請檢查埠綁定。不要啟用 Funnel、建立公開網站或開放雲端防火牆的入站埠。

### 3. 從手機或電腦驗證

連上同一個 tailnet，用有權限的裝置打開 Serve 列出的 HTTPS 網址。先測試網址後加上 `/health`，再回首頁查詢今天的班次，確認有結果且沒有示範警語。若主機檢查正常但裝置連不上，檢查 Tailscale 連線、網址中的埠號，以及 tailnet 存取規則。

### 如何選埠或換埠

| 位置 | 目前設定 | 修改方式 |
| --- | --- | --- |
| Tailscale 私網入口 | HTTPS `8082` | Serve 的 `--https`，也是瀏覽器網址的埠號 |
| VPS 本機 | HTTP `127.0.0.1:8082` | Compose 的主機埠與 Serve 的代理目標必須一致 |
| 容器內 | HTTP `8080` | Go 服務和健康檢查固定使用，保留 Compose 最右側的 `8080` |

本機和私網入口使用不同位址，可以選相同埠號方便記憶。這台主機的 `8080` 和 `8081` 已有服務，專案預設使用 `8082`。日後若要一起換埠，先用 `sudo tailscale serve status` 和 `sudo ss -lnt` 確認新埠可用。在 1Panel 編排修改主機埠並重建，再依上方步驟將 Serve 的 HTTPS 埠和代理目標一起改成新埠。

用新網址驗證成功後，再執行 `sudo tailscale serve --https=8082 off` 移除舊入口。不要使用 `tailscale serve reset`，以免一併移除 PikPak 和 1Panel 的代理。詳見 [Tailscale Serve 指令說明](https://tailscale.com/docs/reference/tailscale-cli/serve)。

### 日後更新

推送 main 後，等 Docker publish 成功，在 1Panel 重新拉取 `ghcr.io/wade00754/tra-commute:latest` 並重建編排。重做主機與裝置驗證。只要本機位址和埠號沒變，就可以沿用原本的 Serve 設定。

## 其他部署方式

以下供手動管理 Compose 或另設網站時參考。已完成上述私網部署可略過，避免重複啟動服務。

### 使用 GitHub Container Registry

先確認 GitHub Actions 的 Docker publish 工作成功，且套件已出現。私人套件需要有讀取權限的 GitHub 帳號和具 read:packages 的 personal access token (classic)。在 VPS 執行以下指令，密碼提示時貼上 token。不要將 token 寫進 Compose 或 Git。

```sh
docker login ghcr.io -u wade00754
```

從儲存庫下載 docker-compose.yml 和 .env.example 到同一目錄，依下方說明建立 .env，再執行 docker compose pull 和 docker compose up -d。健康檢查只檢查 HTTP 服務，正式班表需另外測試。

### 選用 OpenResty

網站反向代理指向 http://127.0.0.1:8082，啟用 HTTPS 與存取驗證。若 OpenResty 使用獨立容器網路，將兩個服務接到同一個 Docker network，再代理到 http://tra-commute:8080。請勿直接公開容器連接埠。

### 更新與回復

```sh
docker compose pull
docker compose up -d
docker compose ps
```

1Panel 可重新拉取映像後重建編排。若要回復到指定版本，把 latest 改成 GHCR 上已有的 sha-xxxxxxx 標籤再執行更新。升級時同步更新 1Panel 編排的 volumes 與 TDX_CACHE_DIR。Compose 使用具名磁碟區 timetable-data，容器重建後會沿用 /data/timetables 中的班表，不要使用 docker compose down -v。依台灣日期在查詢新日期時清除過期檔案。若有臨時改點，停止容器，在磁碟區移除對應的 tra-YYYY-MM-DD.json 再啟動，下次查詢會重新下載。check-tdx 一律直接連線驗證，不讀寫快取。

### 使用交通部 TDX 台鐵班表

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

最後一行用正式金鑰直接驗證當天班表能下載和解析。重新整理頁面確認示範警語消失，再與台鐵官網核對車次。若失敗，執行 `docker compose logs --tail 30`。401 或 403 檢查金鑰與服務權限，429 檢查額度，班表格式錯誤時檢查 tdx.go 的 parse 欄位是否與 TDX 回傳一致。失敗不會改用假班次。

### 選用 Caddy 公開網站

預設只監聽 VPS 本機 8082。手機外出使用時，可透過私人 VPN 或在同一台主機設定 Caddy 專屬子網域，建議加上存取驗證以保護 API 額度。將網域 DNS 指向 VPS，開放 80 和 443，使用 `caddy hash-password` 產生密碼雜湊，替換以下網域與 HASH。

```caddy
rail.example.com {
    basic_auth {
        rider HASH
    }
    reverse_proxy 127.0.0.1:8082
}
```

停止服務用 `docker compose down`。單元測試用 `go test ./...`。

