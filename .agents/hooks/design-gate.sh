#!/bin/sh
# PreToolUse hook (Edit|Write|NotebookEdit): when the file about to change lives
# under frontend/ or admin/ (source, not dependencies or generated files), remind
# Claude that the Designer agent has to run first. Always exits 0: it advises,
# the agent is what gates.
file=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty')

case "$file" in
  */frontend/node_modules/*|*/frontend/dist/*|*/frontend/package-lock.json) exit 0 ;;
  */admin/node_modules/*|*/admin/dist/*|*/admin/package-lock.json) exit 0 ;;
  */frontend/*) app="frontend/" ;;
  */admin/*) app="admin/" ;;
  *) exit 0 ;;
esac

jq -n --arg app "$app" '{
  hookSpecificOutput: {
    hookEventName: "PreToolUse",
    additionalContext: ("This change touches " + $app + ". Rule of this repo: nothing visual is built in frontend/ or admin/ before it exists in the Paper file \"FIFA Dataset — Frontend\". If you have not already run the Designer agent for this change in this session, call it now (Agent tool, subagent_type \"designer\") and follow its verdict before editing; call it again after the code to check for drift. Skip it only when the change is not visual (types, hooks, API client, tests, config).")
  }
}'
