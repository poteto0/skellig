{
  lib,
  buildGoModule,
  go,
}:

(buildGoModule.override { inherit go; }) {
  pname = "skellig";
  version = "0.1.0";

  # Only the Go sources the CLI is built from and the files it embeds, so
  # doc/test/example edits do not invalidate the build.
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.difference (lib.fileset.unions [
      ../go.mod
      ../go.sum
      (lib.fileset.fileFilter (file: file.hasExt "go" && !lib.hasSuffix "_test.go" file.name) ../.)
      # what the CLI embeds with go:embed
      ../client/loader.js
    ]) ../_examples;
  };

  vendorHash = "sha256-A0Q6IGsMNwSxad7GcKpYjxNRlog0Mkb2fg0DFenNgII=";

  subPackages = [ "cmd/skellig" ];

  # Tests run through the devShell in CI (`just unit-test-coverage`); the
  # package build only produces the binary.
  doCheck = false;

  env.CGO_ENABLED = 0;

  ldflags = [
    "-s"
    "-w"
  ];

  meta = {
    description = "Islands architecture framework for Go, built for Cloudflare Workers";
    homepage = "https://github.com/poteto0/skellig";
    license = lib.licenses.mit;
    mainProgram = "skellig";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
