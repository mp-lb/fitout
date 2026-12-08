export PATH="$HOME/.local/share/mise/shims:$PATH"
cd "$HOME"
st=$FITOUT_STATE
skill_dirs=("$HOME/.agents" "$HOME/.agents/skills" "$HOME/.claude/skills" "$HOME/.codex" "$HOME/.codex/skills" "$HOME/.gemini" "$HOME/.gemini/antigravity" "$HOME/.gemini/antigravity/skills")
# Names of globally installed skills, one per line.
global_skills() {
  npx --yes skills ls --global --json 2>/dev/null |
    python3 -I -c 'import json,sys
try: d=json.load(sys.stdin)
except Exception: sys.exit(0)
items = d if isinstance(d, list) else d.get("skills", [])
for s in items: print(s["name"] if isinstance(s, dict) else s)' | sort -u
}
