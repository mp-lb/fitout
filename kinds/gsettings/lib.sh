schema=$FITOUT_PARAM_SCHEMA
st=$FITOUT_STATE

# Records a key's old value (or that it was the default), once.
record_old() {
  [ -e "$st/old/$1" ] && return 0
  if [ "$(gsettings get "$schema" "$1")" = "$(default_of "$1")" ] && [ -n "$path" ] && [ -z "$(dconf read "$path$1")" ]; then
    echo "@default" > "$st/old/$1"
  else
    gsettings get "$schema" "$1" > "$st/old/$1"
  fi
}
# The key's default, read without touching the user's settings.
default_of() { GSETTINGS_BACKEND=memory gsettings get "$schema" "$1"; }
# A relocatable schema comes with its path, as "schema:/path/" (custom shortcuts).
if [[ $schema == *:/* ]]; then
  path=${schema#*:}
else
  path=$(gsettings list-schemas --print-paths | awk -v s="$schema" '$1 == s { print $2 }')
fi

# Whether the string list $1 (gsettings text) contains $2.
list_has() {
  python3 -I -c 'import ast,sys; v=sys.argv[1].removeprefix("@as "); sys.exit(0 if sys.argv[2] in ast.literal_eval(v) else 1)' "$1" "$2"
}
# Prints list $1 with $2 appended (op add) or removed (op remove).
list_edit() {
  python3 -I -c '
import ast, sys
v = ast.literal_eval(sys.argv[1].removeprefix("@as "))
if sys.argv[2] == "add": v.append(sys.argv[3])
else: v = [x for x in v if x != sys.argv[3]]
print(repr(v) if v else "@as []")' "$1" "$2" "$3"
}
