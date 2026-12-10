# The gotops gate, built from the module with no network.
{
  lib,
  buildGoModule,
  git,
}:
buildGoModule {
  pname = "gotops";
  version = "0.0.0";

  src = lib.cleanSource ../.;
  subPackages = [ "cmd/gotops" ];
  nativeCheckInputs = [ git ];
  vendorHash = "sha256-qzubdlM+P/0nH6ryqzzIBqls3TyXIwlDt3doP+zuNX4=";

  ldflags = [
    "-s"
    "-w"
    "-X"
    "main.packageVersion=0.0.0"
  ];

  meta = {
    description = "Gate a Go repository against the Go-TOPS protocol";
    license = with lib.licenses; [
      mit
      asl20
    ];
    mainProgram = "gotops";
  };
}
