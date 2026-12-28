#!/usr/bin/env sh
# Capture the TUI screenshots used in README.md and docs/guides/screenshots-and-walkthrough.md.
#
# usage: scripts/screenshots/capture.sh [output-dir]
#   output-dir defaults to docs/screenshots/v<version from shared/version/version.go>
#
# What it does:
#   1. Builds the daemon, CLI, and TUI into a scratch directory.
#   2. Starts a Dev-environment daemon in tmux, clears and reseeds dev data,
#      and clears the checked-out context (the seed leaves one set, which
#      filters the Issues list down to a single issue).
#   3. Runs the TUI in tmux at 190x50, walks through each view, and captures
#      it with `tmux capture-pane -e`.
#   4. Renders each capture to PNG with render_ansi.py.
#   5. Kills the tmux sessions it started. The user's own daemon is never touched.
#
# Requirements: macOS (the renderer uses system fonts), tmux, Go, python3 with Pillow.
# Key bindings and list positions below match the 1.10 seed data. If the seed or
# the TUI keymap changes, update the steps in this file.

set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)"
RENDER="${ROOT_DIR}/scripts/screenshots/render_ansi.py"
VERSION="$(sed -n 's/^var Version = "\(.*\)"/\1/p' "${ROOT_DIR}/shared/version/version.go")"
OUT_DIR="${1:-${ROOT_DIR}/docs/screenshots/v${VERSION}}"

COLS=190
ROWS=50
TITLE="Crona · Dev"
export CRONA_ENV=Dev

WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/crona-screenshots.XXXXXX")"
BIN_DIR="${WORK_DIR}/bin"
CAP_DIR="${WORK_DIR}/captures"
DAEMON_SESSION="crona-shot-daemon-$$"
TUI_SESSION="crona-shot-tui-$$"
mkdir -p "${BIN_DIR}" "${CAP_DIR}" "${OUT_DIR}"

cleanup() {
	tmux kill-session -t "${TUI_SESSION}" 2>/dev/null || true
	tmux kill-session -t "${DAEMON_SESSION}" 2>/dev/null || true
	rm -rf "${WORK_DIR}"
}
trap cleanup EXIT INT TERM

echo "==> Building binaries into ${BIN_DIR}"
cd "${ROOT_DIR}"
GOCACHE="${GOCACHE:-/tmp/crona-go-cache}" go build -o "${BIN_DIR}/crona-daemon" ./kernel/cmd/crona-daemon
GOCACHE="${GOCACHE:-/tmp/crona-go-cache}" go build -o "${BIN_DIR}/crona" ./cli/cmd/crona
GOCACHE="${GOCACHE:-/tmp/crona-go-cache}" go build -o "${BIN_DIR}/crona-tui" ./tui/cmd/crona-tui

CRONA="${BIN_DIR}/crona"

echo "==> Starting Dev daemon"
tmux new-session -d -s "${DAEMON_SESSION}" -x 200 -y 50 \
	"CRONA_ENV=Dev '${BIN_DIR}/crona-daemon'; sleep 86400"
i=0
until "${CRONA}" daemon info >/dev/null 2>&1; do
	i=$((i + 1))
	if [ "${i}" -gt 60 ]; then
		echo "daemon did not start" >&2
		exit 1
	fi
	sleep 0.5
done

echo "==> Resetting dev data and checked-out context"
"${CRONA}" dev clear >/dev/null
"${CRONA}" dev seed >/dev/null
"${CRONA}" context clear >/dev/null

# capture NAME: snapshot the TUI pane to CAP_DIR/NAME.ans
capture() {
	sleep 2
	tmux capture-pane -t "${TUI_SESSION}" -p -e >"${CAP_DIR}/$1.ans"
}

echo "==> Starting TUI"
tmux new-session -d -s "${TUI_SESSION}" -x "${COLS}" -y "${ROWS}" \
	"CRONA_ENV=Dev PATH='${BIN_DIR}':\$PATH TERM=xterm-256color '${BIN_DIR}/crona-tui'; sleep 86400"
sleep 4

# Walk the views. Each key sequence is followed by a capture.
tmux send-keys -t "${TUI_SESSION}" g        # Today, at today's date
capture today

tmux send-keys -t "${TUI_SESSION}" 2        # Work, Issues sub-view
capture work

tmux send-keys -t "${TUI_SESSION}" 3        # Insights, Review sub-view
capture review

tmux send-keys -t "${TUI_SESSION}" ]        # Insights, Momentum sub-view
capture momentum

tmux send-keys -t "${TUI_SESSION}" 4        # Log, Sessions sub-view
sleep 1
tmux send-keys -t "${TUI_SESSION}" ]        # Log, Check-ins sub-view
capture log-checkins

# Focus: select the fifth Work issue ("Prepare rollout checklist"), start a Pomodoro
tmux send-keys -t "${TUI_SESSION}" 2
sleep 1
tmux send-keys -t "${TUI_SESSION}" Down Down Down Down
sleep 1
tmux send-keys -t "${TUI_SESSION}" f
sleep 1
tmux send-keys -t "${TUI_SESSION}" p
sleep 1
tmux send-keys -t "${TUI_SESSION}" Enter
sleep 1
tmux send-keys -t "${TUI_SESSION}" C-s
capture focus

echo "==> Rendering PNGs into ${OUT_DIR}"
render() {
	python3 "${RENDER}" "${CAP_DIR}/$1.ans" "${OUT_DIR}/$2.png" "${COLS}" "${ROWS}" "${TITLE}" >/dev/null
	echo "    $2.png"
}
render today today-dashboard
render work work-issues
render review insights-review
render momentum insights-momentum
render log-checkins log-checkins
render focus focus-pomodoro

echo "==> Done. Screenshots are in ${OUT_DIR}"
