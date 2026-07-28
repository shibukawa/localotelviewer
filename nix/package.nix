{
  lib,
  buildGoModule,
  version ? "0.0.0-dev",
}:

buildGoModule {
  pname = "localotelviewer";
  inherit version;

  # The web UI build output under internal/viewer/web is committed, so this
  # builds offline without Node.js. Never add a `go generate` step here.
  src = lib.cleanSourceWith {
    src = ../.;
    name = "localotelviewer-source";
    filter =
      path: _type:
      let
        relative = lib.removePrefix (toString ../. + "/") (toString path);
        ignored = [
          ".git"
          ".github"
          ".knowledge"
          "sampleapps"
          "webui/node_modules"
          "nix"
        ];
      in
      !(lib.any (prefix: relative == prefix || lib.hasPrefix "${prefix}/" relative) ignored);
  };

  # Refresh with `nix build .#localotelviewer` whenever go.mod or go.sum changes;
  # the build error reports the expected value.
  vendorHash = "sha256-CiJy86CjWt3AmGGlhDpAXueP04IyedcFqxcTs/tNNvA=";

  # subPackages is intentionally unset: the module has a single main package, so
  # the output is the same, and checkPhase then covers internal/viewer too.

  ldflags = [
    "-s"
    "-w"
    "-X"
    "main.version=${version}"
  ];

  # Tests stub the HTTP client, so they run without network access.
  doCheck = true;

  meta = {
    description = "Ephemeral local OpenTelemetry viewer with OTLP receiver and embedded web UI";
    homepage = "https://github.com/shibukawa/localotelviewer";
    license = [
      lib.licenses.agpl3Only
      lib.licenses.asl20
    ];
    mainProgram = "localotelviewer";
    platforms = lib.platforms.unix;
  };
}
