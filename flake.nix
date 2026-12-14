{
  description = "Tanabe: a semantic terminal palette generator";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      version = nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION);

      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAll = f: nixpkgs.lib.genAttrs systems (s: f nixpkgs.legacyPackages.${s});
    in
    {
      packages = forAll (pkgs: rec {
        tanabe = pkgs.buildGoModule {
          pname = "tanabe";
          inherit version;
          src = ./.;
          vendorHash = null;
          ldflags = [
            "-s"
            "-w"
            "-X main.version=${version}"
          ];
          meta = {
            description = "A semantic terminal palette from an image";
            license = pkgs.lib.licenses.agpl3Only;
            mainProgram = "tanabe";
          };
        };
        default = tanabe;
      });

      devShells = forAll (pkgs: {
        default = pkgs.mkShell { packages = [ pkgs.go ]; };
      });
    };
}
