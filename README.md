# voicevox-timebell

自宅で使ってる時報アプリです。選択した VOICEVOX のキャラクターが時間をお知らせします

## 動作環境構築手順

1. プロジェクトを取得する
    ```bash
    git clone https://github.com/coccoto/voicevox-timebell.git
    cd voicevox-timebell
    ```

2. `.env.example` をコピーして `.env` を作り、`AUDIO_DEVICE` を使用するスピーカーに合わせて書き換える
    ```bash
    cp .env.example .env
    ```

3. 起動する
    ```bash
    sudo docker compose up --build -d
    ```

4. 設定画面 (http://localhost/) にアクセスして、以下の項目を設定する
    - 通知する時間
    - キャラクター選択
    - 音声スタイル

5. 「テスト再生」ボタンを押下して、正常に音声が再生されることを確認する

これで準備完了です

## API エンドポイント一覧

| メソッド | エンドポイント | 説明 |
|---------|---------------|------|
| GET | `/api/config` | 設定を取得する |
| PUT | `/api/config` | 設定を更新する |
| GET | `/api/speakers` | 利用可能な VOICEVOX のキャラクター一覧を取得する |
| POST | `/api/test-play` | 現在時刻の時報をテスト再生する。通知する時間の設定に関係なく再生する |
