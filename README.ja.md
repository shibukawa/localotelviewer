# localotelviewer

[English](README.md)

ローカル開発向けの小さな一時利用型OpenTelemetryビューアーです。OTLP/HTTPレシーバー、上限付きインメモリストレージ、プロセスラッパー、ブラウザUIを一つのGoバイナリに収録しています。

## ビルドと実行

```sh
go build -o otelviewer .
./otelviewer process --open -- your-command
```

ラッパーは子プロセスに次の環境変数を設定します。

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:19999
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

`otelviewer process*` コマンド自身にこの2変数が両方とも定義されている場合、ラッパーは外部コレクターへの明示的な設定とみなします。値を維持したまま、ローカルの収集ポートとWeb UIを起動せず、計装した子プロセスだけを実行します。

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=https://collector.example \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
./otelviewer process-java -- java -jar build/app.jar
```

レシーバーを単独で起動する場合：

```sh
./otelviewer serve --listen 127.0.0.1:4318 --open
```

同じアドレスでUIを配信し、`/v1/traces`、`/v1/logs`、`/v1/metrics` に対するOTLP/HTTP protobufまたはJSONを受信します。テレメトリーはメモリ内だけに保持され、終了時に破棄されます。

### コンテナイメージ

`main`およびバージョンタグへのpush時に、`linux/amd64`と`linux/arm64`のイメージをビルドして`ghcr.io/shibukawa/localotelviewer`へ公開します。Pull Requestでは公開せず、イメージのビルドだけを検証します。

```sh
docker run --rm -p 4318:4318 ghcr.io/shibukawa/localotelviewer:latest
```

イメージはnon-rootユーザーで`serve --listen 0.0.0.0:4318`を起動します。Goバイナリは`CGO_ENABLED=0`、`-trimpath`、`-ldflags="-s -w"`でビルドし、`upx --lzma`で圧縮してdistroless実行イメージへ配置します。同じイメージをローカルでビルドする場合：

```sh
docker build -t localotelviewer .
```

distrolessイメージは単独レシーバー用途です。シェルや`process*`ヘルパーが必要とする各言語のランタイムは含みません。

### 言語別processヘルパー

専用ラッパーはゼロコード計装を有効化し、バージョン別の一時キャッシュを再利用します。アプリケーション本体のビルドや依存パッケージのインストールは行いません。

```sh
./otelviewer process-java -- java -jar build/app.jar
./otelviewer process-python -- python app.py
./otelviewer process-node -- node app.js
./otelviewer process-dotnet -- dotnet build/app.dll
```

必要に応じて `--cwd`、`--service-name`、`--offline` を指定します。JavaはGradle/Maven、Pythonは `VIRTUAL_ENV`、`.venv`、`venv`、`uv.lock`、Node.jsは `package.json`、.NETはプロジェクトファイルから設定を探索します。キャッシュがない場合はランタイム計装だけをダウンロードします。

外部へ通信できない環境では、別の環境で計装を取得して出力ファイルまたはディレクトリをコピーします。

```sh
./otelviewer download java-agent --output opentelemetry-javaagent.jar
./otelviewer download python-instrumentation --venv .venv --output otel-python-wheels
./otelviewer download node-instrumentation --output otel-node
./otelviewer download dotnet-instrumentation --output otel-dotnet
```

コピーした成果物を `--agent`、`--instrumentation-cache`、`--instrumentation` のいずれかで指定し、`--offline` を追加します。
別のコンテナ向け.NETバンドルを準備する場合は `download dotnet-instrumentation --os linux --arch arm64 --libc musl --output otel-dotnet-linux` を使用します。`download node-instrumentation --node-version`は対象Node.jsバージョンをmanifestへ記録します。

### Web UIの開発

ビューアーUIは `webui/` 以下にあるReact、TypeScript、Viteで実装されています。本番ビルドは `internal/viewer/web/` に出力され、Goバイナリへ埋め込まれます。リポジトリのルートから本番アセットを生成します。

```sh
go generate
```

`go generate` は `npm ci` に続いてViteの本番ビルドを実行します。通常の `go build` でNode.jsを必要としないよう、生成された `internal/viewer/web/` のアセットもコミットしてください。

## サンプルアプリケーション

以下のコマンドはリポジトリのルートディレクトリで実行してください。先に `otelviewer` をビルドしておきます。

```sh
go build -o otelviewer .
```

前述の外部コレクター設定がない場合、`process` コマンドはデフォルトでビューアーを `127.0.0.1:19999` で起動し、子プロセスの `OTEL_EXPORTER_OTLP_*` 環境変数を自動設定します。`--open` を付けるとブラウザも開きます。空きポートを自動選択したい場合は `--listen 127.0.0.1:0` を指定します。サンプルを終了するには `Ctrl-C` を入力してください。

### Goサンプル

Go 1.25以降を用意し、次のコマンドで起動します。

```sh
./otelviewer process --open -- go run ./sampleapps/goapp
```

アプリケーションは `http://localhost:8080` で待ち受けます。別のターミナルからリクエストを送り、トレース、ログ、メトリクスを生成します。

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

ポートを変更する場合は、ラッパーの前に `SAMPLE_ADDR` を指定します。

```sh
SAMPLE_ADDR=:8081 ./otelviewer process -- go run ./sampleapps/goapp
```

Goのpprof画面は `http://localhost:8080/debug/pprof/` で確認できます。

### Pythonサンプル（自動計装）

Python 3.11以降を用意し、仮想環境にサンプルの依存パッケージをインストールします。

```sh
cd sampleapps/python
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
cd ../..
```

PythonヘルパーでFlaskアプリケーションを起動します。`.venv`とゼロコード計装ランチャーは自動検出されます。アプリケーションコード自身にはOpenTelemetry SDKの初期化や計装処理を含めていません。

```sh
./otelviewer process-python --cwd sampleapps/python --open -- python app.py
```

`http://localhost:8080` で待ち受けます。Goサンプルと同じ `/`、`/work`、`/error` へのリクエストで、自動計装されたトレース、ログ、メトリクスを生成できます。

### Node.jsサンプル（自動計装）

Node.js 18以降を用意します。依存関係を持たない標準HTTPサーバーで、アプリケーションコードにOpenTelemetryの処理は含まれていません。

```sh
./otelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
```

初回起動時にゼロコード計装パッケージを隔離された一時キャッシュへダウンロードします。アプリケーションは `http://localhost:8080` で待ち受けます。前述の `/`、`/work`、`/error` へのリクエストでテレメトリーを生成できます。

### .NETサンプル（自動計装）

.NET 8 SDKを用意し、フレームワーク依存DLLを先にビルドしてから起動します。

```sh
dotnet build sampleapps/dotnet-auto/dotnet-auto-sample.csproj
./otelviewer process-dotnet --open --cwd sampleapps/dotnet-auto -- \
  dotnet bin/Debug/net8.0/dotnet-auto-sample.dll
```

初回起動時に公式の.NET自動計装バンドルを隔離された一時キャッシュへダウンロードします。アプリケーションにOpenTelemetryのパッケージや初期化処理は含まれておらず、`http://localhost:8080` で待ち受けます。

### Javaサンプル（自動計装）

依存関係を持たないJDK標準HTTPサーバーを、OpenTelemetry Java Agentだけで外部から計装します。JDK 21以降を用意し、先にビルドしてから起動します。

```sh
./sampleapps/java-auto/build.sh
./otelviewer process-java --cwd sampleapps/java-auto --open -- \
  java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

初回起動時にAgentをダウンロードしてキャッシュします。アプリケーションは `http://localhost:8080` で待ち受けます。前述の `/`、`/work`、`/error` へのリクエストでテレメトリーを生成できます。アプリケーションコードにはOpenTelemetryのimportや初期化処理がありません。

### Micronaut Javaサンプル（JVM）

Java 21以降を用意します。Gradle本体のインストールは不要で、同梱のGradle Wrapperを使用します。

```sh
./otelviewer process --cwd sampleapps/java --open -- ./gradlew run
```

Javaアプリケーションも `http://localhost:8080` で待ち受けます。別のターミナルからテレメトリーを生成します。

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

JFRを有効にする方法はサンプル側のREADMEを参照してください。

### Javaサンプル（GraalVM Native Image）

GraalVM JDKと `native-image` を用意し、Native Imageを先にビルドしてから汎用ラッパーで起動します。

```sh
cd sampleapps/java
./gradlew nativeCompile
cd ../..
./otelviewer process --cwd sampleapps/java --open -- \
  build/native/nativeCompile/micronaut-otel-sample
```

各サンプル固有の設定やプロファイル確認方法については、[GoサンプルのREADME](sampleapps/goapp/README.md)、[PythonサンプルのREADME](sampleapps/python/README.md)、[Node.jsサンプルのREADME](sampleapps/node-auto/README.md)、[.NETサンプルのREADME](sampleapps/dotnet-auto/README.md)、[Java AgentサンプルのREADME](sampleapps/java-auto/README.md)、[Micronaut JavaサンプルのREADME](sampleapps/java/README.md) を参照してください。

## ライセンス

Copyright (C) 2026 渋川よしき。本ソフトウェアは[GNU Affero General Public License v3.0 only](LICENSE)（`AGPL-3.0-only`）で提供します。
