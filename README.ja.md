# localotelviewer

[English](README.md)

ローカル開発向けの小さな一時利用型OpenTelemetryビューアーです。OTLP/HTTPレシーバー、上限付きインメモリストレージ、プロセスラッパー、ブラウザUIを一つのGoバイナリに収録しています。

> [!WARNING]
> `localotelviewer`はローカル開発およびデモ専用です。永続ストレージ、高可用性、本番向け認証、運用サポートは備えていません。本番環境では、用途に適した各種マネージド可観測性サービスを利用してください。やむを得ず自前運用する場合は、認証、暗号化、保持期間、バックアップ、スケーリング、アクセス制御、監視・障害対応を適切に構成したOpenTelemetry Collectorとテレメトリバックエンドを使用してください。

## インストール

### Homebrew（macOS）

```sh
brew install shibukawa/tap/localotelviewer
```

Homebrewにはビルド済みバイナリをCaskとして配布しており、CaskのインストールはmacOSのみ対応です。Linuxでは、Nix、`go install`、コンテナイメージ、リリースアーカイブのいずれかを利用してください。

### Nix

flakes（`nix-command` と `flakes` の experimental features）を有効にしておく必要があります。

```sh
nix run github:shibukawa/localotelviewer -- process --open -- your-command
```

プロファイルにインストールする場合：

```sh
nix profile install github:shibukawa/localotelviewer
```

### Go

```sh
go install github.com/shibukawa/localotelviewer@latest
```

### ソースからビルド

Web UIのビルド成果物はリポジトリにコミットされているため、Goツールチェインだけでビルドできます。

```sh
go build -o localotelviewer .
```

### リリースアーカイブ

macOS、Linux、Windowsの`amd64`/`arm64`向けビルド済みアーカイブを、`checksums.txt`とともに各[リリース](https://github.com/shibukawa/localotelviewer/releases)に添付しています。

## 実行

```sh
localotelviewer process --open -- your-command
```

ラッパーは子プロセスに次の環境変数を設定します。

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:19999
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

`localotelviewer process*` コマンド自身にこの2変数が両方とも定義されている場合、ラッパーは外部コレクターへの明示的な設定とみなします。値を維持したまま、ローカルの収集ポートとWeb UIを起動せず、計装した子プロセスだけを実行します。

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=https://collector.example \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
localotelviewer process-java -- java -jar build/app.jar
```

レシーバーを単独で起動する場合：

```sh
localotelviewer serve --listen 127.0.0.1:4318 --open
```

同じアドレスでUIを配信し、`/v1/traces`、`/v1/logs`、`/v1/metrics` に対するOTLP/HTTP protobufまたはJSONを受信します。テレメトリーはメモリ内だけに保持され、終了時に破棄されます。

### Goプログラムへの組み込み

公開`viewer`パッケージを使うと、標準Web UIをアプリケーションへリンクせずに、
レシーバーとスナップショットAPIを同一プロセス内で起動できます。
`127.0.0.1:0`を指定すると、利用可能なループバックポートを自動選択します。

```go
server, err := viewer.New("127.0.0.1:0", 10_000)
if err != nil {
	return err
}
defer server.Shutdown(context.Background())

fmt.Println(server.URL())
stopMonitoring := server.MonitorProcess(child.Process.Pid)
defer stopMonitoring()
```

`github.com/shibukawa/localotelviewer/viewer`としてインポートします。テレメトリーを
受け付ける間は、返されたサーバーを終了せず保持してください。UIを同じアドレスで
配信する場合は、`viewer.New`へ`viewer.WithWebHandler(handler)`を渡します。この
ハンドラはOTLPと`/api/snapshot`が使用しないパスを受け取ります。

標準UIは`github.com/shibukawa/localotelviewer/viewer/webui`から利用できます。
組み込む側でコンポーネントをビルドする必要はありません。

```go
server, err := viewer.New("127.0.0.1:4318", 10_000, viewer.WithWebHandler(webui.Handler()))
```

アセットを別パッケージにしているのは意図的です。`viewer`だけをインポートしても
静的ファイルはリンクされず、`viewer/webui`のインポートがアセットを取り込む明示的な
選択になります。自前でラップする場合は`webui.FS()`が同じツリーを返します。

このビルドはコンポーネントを既定値で描画します。UIとレシーバーが同じアドレスを
共有している限りはこれで正しく動作します。プロパティを上書きしたい場合、特に
レシーバーが独自のアドレスを持ち`otlpEndpoint`を指定したい場合は、後述のように
コンポーネントを自前でビルドしてください。

新しいlistenerを開かず既存HTTPサーバーを使う場合は、listenerを持たないハンドラを
マウントします。

```go
otelHandler := viewer.NewHandler(
	10_000,
	viewer.WithWebHandler(webui.Handler()),
)

mux.Handle("/observability/", http.StripPrefix("/observability", otelHandler))
stopMonitoring := otelHandler.MonitorProcess(child.Process.Pid)
defer stopMonitoring()
```

この例では`/observability`をOTLPのベースエンドポイントとして指定します。
`StripPrefix`後のハンドラは`/v1/traces`、`/v1/logs`、`/v1/metrics`、
`/api/snapshot`を受け取ります。UIはプレフィックスに自力で追従します。アセットを
相対パスで参照し、スナップショットAPIを配信されたドキュメントからの相対で解決する
ため、ホスト側でパスを列挙したり書き換えたりする必要はありません。

1つのハンドラは複数のアドレスにマウントでき、ストアは共有されます。レシーバーは
専用ポートを保ちつつ、UIだけをコンソール上に置く構成が可能です。

```go
go (&http.Server{Handler: otelHandler}).Serve(receiverListener)
mux.Handle("/telemetry/", http.StripPrefix("/telemetry", otelHandler))
```

このように両者を分離した場合は、後述の`otlpEndpoint`プロパティで表示するアドレスを
指定してください。指定しない場合、UIは自身のアドレスを表示します。

### コンテナイメージ

`main`およびバージョンタグへのpush時に、`linux/amd64`と`linux/arm64`のイメージをビルドして`ghcr.io/shibukawa/localotelviewer`へ公開します。Pull Requestでは公開せず、イメージのビルドだけを検証します。

```sh
docker run --rm -p 4318:4318 ghcr.io/shibukawa/localotelviewer:latest
```

アプリケーションイメージへ`localotelviewer`を組み込む場合は、公開イメージを名前付きステージとして参照し、アプリケーションの最終ランタイムステージへ`/localotelviewer`だけをコピーします。Pythonアプリケーションの場合：

```dockerfile
ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM python:3.13-slim AS application
WORKDIR /app
COPY requirements.txt app.py ./
RUN pip install --no-cache-dir -r requirements.txt

COPY --from=localotelviewer /localotelviewer ./localotelviewer

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process", "--listen", "0.0.0.0:19999", "--"]
CMD ["python", "app.py"]
```

アプリケーションとビューアーの両方のポートを公開して、ビルド・起動します。

```sh
docker build -t my-app-with-localotelviewer .
docker run --rm -p 8080:8080 -p 19999:19999 my-app-with-localotelviewer
```

アプリケーションは`http://localhost:8080`、ビューアーは`http://localhost:19999`で開きます。Go、Node.js、Java、.NETでは、最終ランタイムステージ、コピーするアプリケーションファイル、`CMD`を置き換えてください。ゼロコード自動計装を使う場合は`process`の代わりに`process-python`、`process-node`、`process-java`、`process-dotnet`を使用します。完全な例は`sampleapps/`以下にあります。

イメージはnon-rootユーザーで`serve --listen 0.0.0.0:4318`を起動します。Goバイナリは`CGO_ENABLED=0`、`-trimpath`、`-ldflags="-s -w"`でビルドし、`upx --lzma`で圧縮してdistroless実行イメージへ配置します。同じイメージをローカルでビルドする場合：

```sh
docker build -t localotelviewer .
```

distrolessイメージは単独レシーバー用途です。シェルや`process*`ヘルパーが必要とする各言語のランタイムは含みません。

### 言語別processヘルパー

専用ラッパーはゼロコード計装を有効化し、バージョン別の一時キャッシュを再利用します。アプリケーション本体のビルドや依存パッケージのインストールは行いません。

```sh
localotelviewer process-java -- java -jar build/app.jar
localotelviewer process-python -- python app.py
localotelviewer process-node -- node app.js
localotelviewer process-dotnet -- dotnet build/app.dll
```

必要に応じて `--cwd`、`--service-name`、`--offline` を指定します。JavaはGradle/Maven、Pythonは `VIRTUAL_ENV`、`.venv`、`venv`、`uv.lock`、Node.jsは `package.json`、.NETはプロジェクトファイルから設定を探索します。キャッシュがない場合はランタイム計装だけをダウンロードします。

外部へ通信できない環境では、別の環境で計装を取得して出力ファイルまたはディレクトリをコピーします。

```sh
localotelviewer download java-agent --output opentelemetry-javaagent.jar
localotelviewer download python-instrumentation --venv .venv --output otel-python-wheels
localotelviewer download node-instrumentation --output otel-node
localotelviewer download dotnet-instrumentation --output otel-dotnet
```

コピーした成果物を `--agent`、`--instrumentation-cache`、`--instrumentation` のいずれかで指定し、`--offline` を追加します。
別のコンテナ向け.NETバンドルを準備する場合は `download dotnet-instrumentation --os linux --arch arm64 --libc musl --output otel-dotnet-linux` を使用します。`download node-instrumentation --node-version`は対象Node.jsバージョンをmanifestへ記録します。

### Goのコンパイル時自動計装

Goでは`localotelviewer`独自の言語別ヘルパーは必要ありません。[OpenTelemetry Go Compile-Time Instrumentation v1](https://opentelemetry.io/blog/2026/go-compile-time-instrumentation-v1/)を使うと、ソースコードを変更せず、ランタイムAgentも追加せずに、ビルド時にアプリケーション、依存ライブラリ、標準ライブラリへ計装を組み込めます。ビルドラッパーの`otelc`をインストールしてアプリケーションをビルドし、生成したバイナリを汎用の`process`コマンドで起動します。

```sh
go install go.opentelemetry.io/otelc/tool/cmd/otelc@latest
otelc go build -o myapp .
localotelviewer process --open -- ./myapp
```

実行時のローカルOTLP/HTTPエクスポーター設定は`localotelviewer`が、ビルド時の計装は`otelc`が担当します。v1が対応するライブラリは`net/http`、`database/sql`、gRPC、Redis、Goランタイムメトリクスなどに限られるため、ゼロコード計装を前提にする前に[最新の対応ライブラリ一覧](https://opentelemetry.io/docs/zero-code/go/compile-time/supported-libraries/)を確認してください。カスタムスパンやドメイン固有のテレメトリーには、手動計装を併用できます。

### Web UIの開発

ビューアーUIは `webui/` 以下にあるReact、TypeScript、Viteで実装されています。本番ビルドは `viewer/webui/web/` に出力され、`viewer/webui`パッケージがGoバイナリへ埋め込みます。`viewer`だけをインポートした場合、このアセットは含まれません。ビルドは相対`base`を使うため、生成される`index.html`は`./assets/…`を参照し、任意のパスプレフィックス配下で動作します。リポジトリのルートから本番アセットを生成します。

Routerに依存しない`OtelViewer`コンポーネントは、別のReactアプリケーションにも
組み込めます。

```tsx
import { OtelViewer } from "./OtelViewer";
import "./style.css";

export function TelemetryPane() {
  return (
    <OtelViewer
      otlpEndpoint="http://127.0.0.1:4318"
      initialView="activity"
      pollIntervalMs={2_000}
      theme="dark"
    />
  );
}
```

コンポーネントが扱うアドレスは2種類あり、それぞれ別のプロパティです。

- `apiBase`はスナップショットAPIの位置です。既定値は現在のドキュメントのディレクトリ
  なので、`/telemetry/`で配信されたビューアーは`/telemetry/api/snapshot`を読み、
  ルートで配信された場合は従来どおりに動作します。APIが本当に別ホストにある場合だけ
  指定し、そのときは同一オリジンのプロキシを使うかCORSを明示的に設定してください。
- `otlpEndpoint`は画面に表示・コピーされる、エクスポーター設定用のアドレスです。
  既定値は`apiBase`で、レシーバーとUIが同じlistenerを共有している間はこれが正しい
  値になります。レシーバーが独自のアドレスを持つ場合に指定すると、UI自身のアドレスを
  エクスポート先として案内してしまう事態を避けられます。

`apiEndpoint`は`apiBase`の非推奨エイリアスとして引き続き受け付けます。
親アプリケーションのテーマに合わせる場合は`theme="dark"`または`theme="light"`を
渡します。ビューアーのテーマ切り替え操作は`onThemeChange`で受け取れます。

```sh
go generate
```

`go generate` は `npm ci` に続いてViteの本番ビルドを実行します。通常の `go build` でNode.jsを必要としないよう、生成された `internal/viewer/web/` のアセットもコミットしてください。

## サンプルアプリケーション

以下のコマンドはリポジトリのルートディレクトリで実行してください。先に `localotelviewer` をビルドしておきます。

```sh
go build -o localotelviewer .
```

前述の外部コレクター設定がない場合、`process` コマンドはデフォルトでビューアーを `127.0.0.1:19999` で起動し、子プロセスの `OTEL_EXPORTER_OTLP_*` 環境変数を自動設定します。`--open` を付けるとブラウザも開きます。空きポートを自動選択したい場合は `--listen 127.0.0.1:0` を指定します。サンプルを終了するには `Ctrl-C` を入力してください。

### Goサンプル

Go 1.25以降を用意し、次のコマンドで起動します。

```sh
localotelviewer process --open -- go run ./sampleapps/goapp
```

アプリケーションは `http://localhost:8080` で待ち受けます。別のターミナルからリクエストを送り、トレース、ログ、メトリクスを生成します。

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

`/work`は、約10個の子スパン、ランダムな遅延と値、ときどき発生する下流エラーを含むデモ向けのcheckoutトレースを生成します。必ず成功させる場合は`error=false`、エラーを強制する場合は`error=true`を指定します。

ポートを変更する場合は、ラッパーの前に `SAMPLE_ADDR` を指定します。

```sh
SAMPLE_ADDR=:8081 localotelviewer process -- go run ./sampleapps/goapp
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
localotelviewer process-python --cwd sampleapps/python --open -- python app.py
```

`http://localhost:8080` で待ち受けます。Goサンプルと同じ `/`、`/work`、`/error` へのリクエストで、自動計装されたトレース、ログ、メトリクスを生成できます。

### Node.jsサンプル（自動計装）

Node.js 18以降を用意します。依存関係を持たない標準HTTPサーバーで、アプリケーションコードにOpenTelemetryの処理は含まれていません。

```sh
localotelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
```

初回起動時にゼロコード計装パッケージを隔離された一時キャッシュへダウンロードします。アプリケーションは `http://localhost:8080` で待ち受けます。前述の `/`、`/work`、`/error` へのリクエストでテレメトリーを生成できます。

### .NETサンプル（自動計装）

.NET 8 SDKを用意し、フレームワーク依存DLLを先にビルドしてから起動します。

```sh
dotnet build sampleapps/dotnet-auto/dotnet-auto-sample.csproj
localotelviewer process-dotnet --open --cwd sampleapps/dotnet-auto -- \
  dotnet bin/Debug/net8.0/dotnet-auto-sample.dll
```

初回起動時に公式の.NET自動計装バンドルを隔離された一時キャッシュへダウンロードします。アプリケーションにOpenTelemetryのパッケージや初期化処理は含まれておらず、`http://localhost:8080` で待ち受けます。

### Javaサンプル（自動計装）

依存関係を持たないJDK標準HTTPサーバーを、OpenTelemetry Java Agentだけで外部から計装します。JDK 21以降を用意し、先にビルドしてから起動します。

```sh
./sampleapps/java-auto/build.sh
localotelviewer process-java --cwd sampleapps/java-auto --open -- \
  java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

初回起動時にAgentをダウンロードしてキャッシュします。アプリケーションは `http://localhost:8080` で待ち受けます。前述の `/`、`/work`、`/error` へのリクエストでテレメトリーを生成できます。アプリケーションコードにはOpenTelemetryのimportや初期化処理がありません。

### Micronaut Javaサンプル（JVM）

Java 21以降を用意します。Gradle本体のインストールは不要で、同梱のGradle Wrapperを使用します。

```sh
localotelviewer process --cwd sampleapps/java --open -- ./gradlew run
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
localotelviewer process --cwd sampleapps/java --open -- \
  build/native/nativeCompile/micronaut-otel-sample
```

各サンプル固有の設定やプロファイル確認方法については、[GoサンプルのREADME](sampleapps/goapp/README.md)、[PythonサンプルのREADME](sampleapps/python/README.md)、[Node.jsサンプルのREADME](sampleapps/node-auto/README.md)、[.NETサンプルのREADME](sampleapps/dotnet-auto/README.md)、[Java AgentサンプルのREADME](sampleapps/java-auto/README.md)、[Micronaut JavaサンプルのREADME](sampleapps/java/README.md) を参照してください。

## ライセンス

Copyright (C) 2026 渋川よしき。本ソフトウェアは、
[GNU Affero General Public License v3.0 only](LICENSE-AGPL-3.0)または
[Apache License 2.0](LICENSE-APACHE-2.0)のいずれかを選択して利用できる
デュアルライセンス（`AGPL-3.0-only OR Apache-2.0`）で提供します。
詳細は[LICENSE](LICENSE)を参照してください。
