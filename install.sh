#!/usr/bin/env sh
set -eu

REPO="mrpunkdasilva/fulgur-cli"
INSTALL_DIR="${FULGUR_INSTALL_DIR:-$HOME/.local/bin}"
BINARY_NAME="fulgur"

detect_os() {
  case "$(uname -s)" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)
      echo "Error: unsupported OS '$(uname -s)'." >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "Error: unsupported architecture '$(uname -m)'." >&2
      exit 1
      ;;
  esac
}

ensure_path_entry() {
  dir="$1"
  case ":$PATH:" in
    *":$dir:"*) return 0 ;;
  esac

  line="export PATH=\"\$PATH:$dir\""
  for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    if [ -f "$rc" ]; then
      if ! grep -Fq "$dir" "$rc" 2>/dev/null; then
        printf '\n%s\n' "$line" >> "$rc"
        echo "Added $dir to $rc"
      fi
    fi
  done
}

install_from_release() {
  os="$1"
  arch="$2"
  asset="${BINARY_NAME}_${os}_${arch}.tar.gz"
  url="https://github.com/${REPO}/releases/latest/download/${asset}"
  tmpdir="$(mktemp -d)"
  trap 'rm -rf "$tmpdir"' EXIT INT TERM

  if ! curl -fsSL "$url" -o "$tmpdir/$asset" 2>/dev/null; then
    return 1
  fi

  mkdir -p "$INSTALL_DIR"
  tar -xzf "$tmpdir/$asset" -C "$tmpdir"
  chmod +x "$tmpdir/$BINARY_NAME"
  mv "$tmpdir/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
  echo "Installed $BINARY_NAME from GitHub Release to $INSTALL_DIR/$BINARY_NAME"
  return 0
}

install_from_go() {
  if ! command -v go >/dev/null 2>&1; then
    echo "Error: no prebuilt release found and Go is not installed." >&2
    echo "Install Go 1.23+ or publish a release tag (v*) on GitHub." >&2
    exit 1
  fi

  echo "No prebuilt release available yet — installing via 'go install'..."
  go install "github.com/${REPO}@latest"

  gopath_bin="$(go env GOPATH)/bin"
  mkdir -p "$INSTALL_DIR"
  ln -sf "$gopath_bin/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
  echo "Symlinked $INSTALL_DIR/$BINARY_NAME -> $gopath_bin/$BINARY_NAME"
}

main() {
  os="$(detect_os)"
  arch="$(detect_arch)"

  echo "Installing Fulgur (${os}/${arch})..."
  if ! install_from_release "$os" "$arch"; then
    install_from_go
  fi

  ensure_path_entry "$INSTALL_DIR"
  echo ""
  echo "Done! Run:"
  echo "  $INSTALL_DIR/$BINARY_NAME --help"
}

main "$@"
