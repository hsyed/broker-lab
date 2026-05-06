{
  description = "broker-lab: Redpanda, RabbitMQ, and Go broker tooling";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
      ...
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs { inherit system; };
      in
      {
        devShells.default = pkgs.mkShell {
          name = "broker-lab";
          packages = with pkgs; [
            go
            kubectl
            kind
            ko
            tilt
            kubernetes-helm
            kcl
            kubectl-gadget
          ];

          shellHook = ''
            echo "broker-lab dev shell"
            echo "  go:       $(go version)"
            echo "  kind:     $(kind --version)"
            echo "  ko:       $(ko version)"
            echo "  tilt:     $(tilt version)"
            echo "  helm:     $(helm version --short)"
            echo "  kubectl:  $(kubectl version --client --short 2>/dev/null || kubectl version --client)"
            echo "  kcl:      $(kcl --version 2>/dev/null || true)"
            echo "  ig:       $(kubectl-gadget version 2>/dev/null | head -1)"
          '';
        };
      }
    );
}
