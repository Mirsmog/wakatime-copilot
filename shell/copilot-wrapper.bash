# wakatime-copilot
_wakatime_copilot_start() {
    local repo
    repo=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
    wakatime-copilot watch "$repo" &>/dev/null &
    export WAKATIME_COPILOT_PID=$!
}

_wakatime_copilot_stop() {
    if [[ -n "$WAKATIME_COPILOT_PID" ]]; then
        kill "$WAKATIME_COPILOT_PID" 2>/dev/null
        unset WAKATIME_COPILOT_PID
    fi
}

copilot() {
    _wakatime_copilot_start
    command copilot "$@"
    _wakatime_copilot_stop
}
# end wakatime-copilot
