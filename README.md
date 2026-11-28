# voicevox-timebell
自宅で使ってる時報アプリです。お気に入りの VOICEVOX のキャラクターが毎時時間をお知らせします。

## 動作環境
- Raspberry Pi 5
- Ubuntu 24.04

## 動作環境構築手順
1. プロジェクトをセットアップする。
    - git clone https://github.com/coccoto/voicevox-timebell.git
    - cd voicevox-timebell
    - sudo docker compose up --build
2. 設定画面 (http://localhost/) にアクセスして、以下の項目を設定する。
    - 通知する時間
    - キャラクター選択
    - 音声スタイル
3. 「テスト再生」ボタンを押下して、正常に音声が再生されることを確認する。

これで準備完了です。設定内容に応じて、自動で時間をお知らせします。

## API エンドポイント一覧

| メソッド | エンドポイント | 説明 |
|---------|---------------|------|
| GET | `/api/config` | 設定を取得する。 |
| PUT | `/api/config` | 設定を更新する。 |
| GET | `/api/speakers` | 利用可能な VOICEVOX のキャラクター一覧を取得する。 |
| POST | `/api/test-play` | 現在時刻の時報をテスト再生する。通知する時間の設定に関係なく再生する。 |

## 音量調整
- amixer sset 'Master' {volume}%

## 再生デバイスの設定
- 再生デバイスは、`docker-compose.yml` の環境変数 `AUDIO_DEVICE` で指定する。`docker-compose.yml` には `plughw:1,0` を設定している。
- 使えるデバイスは、ホストで `aplay -l` を実行して確認する。

## 設定の保存場所
- 設定は、ホストの `./storage/config.json` に保存する。コンテナを作り直しても設定は消えない。
