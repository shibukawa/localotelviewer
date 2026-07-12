# localotelviewer

[English](README.md)

ローカル開発向けの小さな一時利用型OpenTelemetryビューアーです。OTLP/HTTPレシーバー、上限付きインメモリストレージ、プロセスラッパー、ブラウザUIを一つのGoバイナリに収録しています。

## ビルドと実行

```sh
go build -o otelviewer .
./otelviewer process --listen 127.0.0.1:0 --open -- your-command
```

ラッパーは子プロセスに次の環境変数を設定します。

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:<port>
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

レシーバーを単独で起動する場合：

```sh
./otelviewer serve --listen 127.0.0.1:4318 --open
```

同じアドレスでUIを配信し、`/v1/traces`、`/v1/logs`、`/v1/metrics` に対するOTLP/HTTP protobufまたはJSONを受信します。テレメトリーはメモリ内だけに保持され、終了時に破棄されます。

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

`process` コマンドはビューアーを空きポートで起動し、子プロセスの `OTEL_EXPORTER_OTLP_*` 環境変数を自動設定します。`--open` を付けるとブラウザも開きます。サンプルを終了するには `Ctrl-C` を入力してください。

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

OpenTelemetryのゼロコード計装ランチャー経由でFlaskアプリケーションを起動します。アプリケーションコード自身にはOpenTelemetry SDKの初期化や計装処理を含めていません。

```sh
./otelviewer process --open -- sh -c \
  'cd sampleapps/python && .venv/bin/opentelemetry-instrument .venv/bin/python app.py'
```

`http://localhost:8080` で待ち受けます。Goサンプルと同じ `/`、`/work`、`/error` へのリクエストで、自動計装されたトレース、ログ、メトリクスを生成できます。

### Javaサンプル（JVM）

Java 21以降を用意します。Gradle本体のインストールは不要で、同梱のGradle Wrapperを使用します。

```sh
./otelviewer process --open -- sh -c 'cd sampleapps/java && ./run-jvm.sh'
```

Javaアプリケーションも `http://localhost:8080` で待ち受けます。別のターミナルからテレメトリーを生成します。

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

終了時にJFR記録が `sampleapps/java/build/profiles/micronaut-jvm.jfr` に保存されます。JFRが不要な場合は、次のように直接Gradleの `run` タスクをラップできます。

```sh
./otelviewer process -- sh -c 'cd sampleapps/java && ./gradlew run'
```

### Javaサンプル（GraalVM Native Image）

GraalVM JDKと `native-image` を用意して、次のコマンドを実行します。初回はNative Imageのビルドに時間がかかります。

```sh
./otelviewer process --open -- sh -c 'cd sampleapps/java && ./run-native.sh'
```

終了時のJFR記録は `sampleapps/java/build/profiles/micronaut-native.jfr` に保存されます。各サンプル固有の設定やプロファイル確認方法については、[GoサンプルのREADME](sampleapps/goapp/README.md)、[PythonサンプルのREADME](sampleapps/python/README.md)、[JavaサンプルのREADME](sampleapps/java/README.md) を参照してください。
