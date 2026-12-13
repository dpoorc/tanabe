{
  description = "Tanabe: a semantic terminal palette generator";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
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
          version = "0.1.0";
          src = ./.;
          vendorHash = null;
          ldflags = [
            "-s"
            "-w"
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
