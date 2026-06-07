{
  description = "Clinica Torrealba Flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-26.05";
    nixpkgs-unstable.url = "github:nixos/nixpkgs/nixos-unstable";
    templ.url = "github:a-h/templ";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      nixpkgs-unstable,
      flake-utils,
      templ,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs { inherit system; };
        pkgs-unstable = import nixpkgs-unstable { inherit system; };
        templ-cli = templ.packages.${system}.templ;
        projectName = "clinicatorrealba";
      in
      let
        app = pkgs-unstable.buildGoModule {
          pname = projectName;
          version = "2.0.1";
          src = ./.;

          vendorHash = "sha256-7KZe028i54yv8aXoNqPACcgzn6fl4HtHgA/xHKHhPCg=";

          env.CGO_ENABLED = "0";

          preBuild = ''
            ${templ-cli}/bin/templ generate

            ${pkgs.tailwindcss_4}/bin/tailwindcss \
              -i ./static/css/input.css \
              -o ./static/css/styles.css \
              --minify
          '';

          postInstall = ''
            mv $out/bin/cmd $out/bin/${projectName}
            cp -r ./static $out/static
            cp -r ./public $out/public
          '';
        };
      in
      {
        packages.default = app;

        packages.dockerImage = pkgs.dockerTools.buildLayeredImage {
          name = projectName;
          tag = "latest";
          contents = [ pkgs.cacert app ];
          config = {
            Cmd = [ "${app}/bin/${projectName}" ];
            WorkingDir = "${app}";
            ExposedPorts = { "3000/tcp" = { }; };
          };
        };

        # Development shell
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            pkgs-unstable.go
            pkgs-unstable.air
            templ-cli
            bun
            fswatch
            watchman
            tailwindcss_4
            flyctl
          ];

          shellHook = ''
            make help
            # exec zsh
          '';
        };
      }
    );
}
