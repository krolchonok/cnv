#!/usr/bin/env bash
set -euo pipefail

# Build locally and install for the current user; no sudo required.
root="$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
bin_dir="${HOME:?HOME is not set}/.local/bin"

if ! command -v go >/dev/null 2>&1; then
  printf 'Ошибка: установите Go 1.22 или новее: https://go.dev/dl/\n' >&2
  exit 1
fi

mkdir -p -- "$bin_dir"
(cd "$root" && go build -o "$bin_dir/cnv" .)
printf 'Установлено: %s/cnv\n' "$bin_dir"

case ":${PATH:-}:" in
  *":$bin_dir:"*) printf 'Команда cnv уже доступна в PATH.\n' ;;
  *)
    printf '\nДобавьте в конфигурацию вашей оболочки (~/.bashrc или ~/.zshrc):\n'
    printf 'export PATH="$HOME/.local/bin:$PATH"\n'
    printf '\nЗатем откройте новый терминал или выполните эту строку сейчас.\n'
    ;;
esac
