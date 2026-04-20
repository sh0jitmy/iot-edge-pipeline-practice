# IoT Edge Pipeline Practice

工場センサーデータをエッジで収集・集計し、S3互換オブジェクトストレージへアップロードするパイプラインです。

## アーキテクチャ

```
[sensor-sim] --MQTT--> [Mosquitto] --> [eKuiper (ストリーム処理)] --> [go-service (集計)] --> [S3]
```

| コンポーネント | 役割 |
|---|---|
| **sensor-sim** | 仮想センサーデータ (temperature / voltage / airflow / contact) を2秒ごとにMQTT送信するGoシミュレーター |
| **Mosquitto** | MQTTブローカー (eclipse-mosquitto) |
| **eKuiper** | エッジ向けストリーム処理エンジン。MQTTトピック `factory/+/+` を購読し、HTTP経由でgo-serviceへ転送 |
| **go-service** | センサーデータをメモリ内で1分単位に集計 (avg/max/min) し、10秒ごとにS3へフラッシュ |

## ディレクトリ構成

```
.
├── docker-compose.yml    # Mosquitto + eKuiper
├── sensor-sim/           # MQTTセンサーシミュレーター (Go)
├── go-service/           # 集計・S3アップロードサービス (Go)
├── streams.json          # eKuiper ストリーム定義
├── rules.json            # eKuiper ルール定義
├── init-ruleset.sh       # eKuiper へストリーム/ルールを登録するスクリプト
└── .env.example          # 環境変数テンプレート
```

## セットアップ

### 1. 環境変数を設定

```sh
cp .env.example env.sh
# env.sh を編集して各値を設定
source env.sh
```

| 変数 | 説明 |
|---|---|
| `S3_BUCKET` | アップロード先バケット名 |
| `AWS_REGION` | リージョン |
| `AWS_ENDPOINT` | S3互換エンドポイントURL |
| `AWS_ACCESS_KEY_ID` | アクセスキーID |
| `AWS_SECRET_ACCESS_KEY` | シークレットアクセスキー |

### 2. MQTTブローカーとeKuiperを起動

```sh
docker compose up -d
```

### 3. eKuiperにストリームとルールを登録

```sh
./init-ruleset.sh
```

### 4. go-serviceを起動

```sh
cd go-service
go run main.go
```

### 5. センサーシミュレーターを起動

```sh
cd sensor-sim
go run main.go
```

## データフロー詳細

1. `sensor-sim` がトピック `factory/dev01/<metric>` へJSONを2秒ごとにパブリッシュ
2. eKuiper の `sensor_stream` が全トピック (`factory/+/+`) を購読
3. eKuiper ルール `passthrough` が `http://host.docker.internal:8080/ingest` へPOST転送
4. `go-service` の `/ingest` エンドポイントがデータを受信し、1分単位のキー (`device|metric|timestamp`) でメモリに集計
5. 10秒ごとのフラッシュで完了した分のデータをS3へ `device_<id>/date_<YYYY-MM-DD>/<unix>.json` として保存

## S3アップロード形式

```json
[
  {
    "device_id": "dev01",
    "metric": "temperature",
    "avg": 24.5,
    "max": 29.8,
    "min": 20.1,
    "ts": 1713600000
  }
]
```

## ポート一覧

| ポート | サービス |
|---|---|
| `1883` | Mosquitto (MQTT) |
| `9081` | eKuiper REST API |
| `8080` | go-service HTTP |
