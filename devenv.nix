{
  pkgs,
  lib,
  config,
  inputs,
  ...
}: let
  garageDir = "${config.devenv.state}/garage";
in {
  # https://devenv.sh/basics/
  env = {
    GREET = "devenv";
    CGO_ENABLE = "0";
    GARAGE_ENDPOINT = "http://127.0.0.1:${toString config.processes.garage.ports.admin.value}";
    GARAGE_TOKEN = config.services.garage.adminToken;
  };

  # https://devenv.sh/packages/
  # golangci-lint: CI pins v2.12.2 (reusable-go-lint.yml). nixpkgs may differ; prefer matching CI.
  packages = with pkgs; [
    garage-webui
    git
    golangci-lint
    jq
    markdownlint-cli
    opentofu
    xdg-utils
  ];

  # https://devenv.sh/languages/
  languages.go = {
    enable = true;
    # version = "1.26.4";
  };

  # https://devenv.sh/processes/
  # processes.dev.exec = "${lib.getExe pkgs.watchexec} -n -- ls -la";

  # https://devenv.sh/services/
  services.garage = {
    enable = true;
    package = pkgs.garage_2;
    adminToken = "devtoken";
    afterStart = ''
      mkdir -p ${garageDir}
      printf '%s\n' "http://127.0.0.1:${toString config.processes.garage.ports.admin.value}" \
        > ${garageDir}/.admin-endpoint
    '';
  };

  # https://devenv.sh/scripts/
  scripts = {
    hello.exec = ''
      echo hello from $GREET
    '';
    start-garage-webui.exec = ''
      CONFIG_PATH="$GARAGE_CONFIG_FILE" garage-webui
    '';
    wait-garage.exec = ''
      set -euo pipefail
      _garage_state="${garageDir}"
      _deadline=$((SECONDS + 120))
      while true; do
        if devenv processes status garage 2>/dev/null | grep -q 'Phase:[[:space:]]*ready' \
          && [ -f "$_garage_state/.admin-endpoint" ]; then
          break
        fi
        if [ "$SECONDS" -ge "$_deadline" ]; then
          echo "Timed out waiting for Garage to become ready." >&2
          exit 1
        fi
        sleep 1
      done
      export GARAGE_ENDPOINT="$(cat "$_garage_state/.admin-endpoint")"
      echo "Garage ready at GARAGE_ENDPOINT=$GARAGE_ENDPOINT"
    '';
    test-unit.exec = ''
      make test
    '';
    test-acc.exec = ''
      set -euo pipefail
      wait-garage
      make testacc
    '';
    cover-acc.exec = ''
      set -euo pipefail
      wait-garage
      make coveracc
    '';
    cover-acc-text.exec = ''
      set -euo pipefail
      make coveracc-func
    '';
    cover-acc-html.exec = ''
      set -euo pipefail
      make coveracc-html
      if command -v xdg-open >/dev/null 2>&1; then
        xdg-open coverage-acc.html >/dev/null 2>&1 &
      elif command -v open >/dev/null 2>&1; then
        open coverage-acc.html
      else
        echo "Open coverage-acc.html in your browser."
      fi
    '';
    test-all.exec = ''
      set -euo pipefail
      make test
      wait-garage
      make testacc
    '';
    reset-garage = {
      description = "Wipe local Garage data and restart devenv Garage services";
      exec = ''
        set -euo pipefail
        _garage_state="${garageDir}"

        echo "Stopping Garage processes..."
        devenv processes stop garage 2>/dev/null || true
        devenv processes stop garage-configure 2>/dev/null || true

        if [ -d "$_garage_state" ]; then
          echo "Removing $_garage_state ..."
          rm -rf "$_garage_state"
        fi

        echo "Starting Garage services..."
        devenv processes start garage
        devenv processes start garage-configure

        echo "Waiting for Garage to become ready..."
        _deadline=$((SECONDS + 120))
        while true; do
          if devenv processes status garage 2>/dev/null | grep -q 'Phase:[[:space:]]*ready' \
            && [ -f "$_garage_state/.admin-endpoint" ]; then
            break
          fi
          if [ "$SECONDS" -ge "$_deadline" ]; then
            echo "Timed out waiting for Garage to become ready." >&2
            exit 1
          fi
          sleep 1
        done

        _endpoint_file="$_garage_state/.admin-endpoint"
        if [ -f "$_endpoint_file" ]; then
          export GARAGE_ENDPOINT="$(cat "$_endpoint_file")"
          echo "Garage reset complete. GARAGE_ENDPOINT=$GARAGE_ENDPOINT"
        else
          echo "Garage reset complete (admin endpoint file not yet written)."
        fi
      '';
    };
  };

  # https://devenv.sh/basics/
  enterShell = ''
    hello         # Run scripts directly
    git --version # Use packages
    go version
    _endpoint_file="${garageDir}/.admin-endpoint"
    if [ -f "$_endpoint_file" ]; then
      export GARAGE_ENDPOINT="$(cat "$_endpoint_file")"
    fi
    unset _endpoint_file
  '';

  # https://devenv.sh/tasks/
  # tasks = {
  #   "myproj:setup".exec = "mytool build";
  #   "devenv:enterShell".after = [ "myproj:setup" ];
  # };

  # https://devenv.sh/tests/
  enterTest = ''
    set -euo pipefail
    test-all
  '';

  # https://devenv.sh/git-hooks/
  git-hooks.hooks.markdownlint = {
    enable = true;
    excludes = [
      "^docs/"
      "^\\.cursor/"
    ];
  };

  # See full reference at https://devenv.sh/reference/options/
}
