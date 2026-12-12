project=$FITOUT_PARAM_PROJECT
st=$FITOUT_STATE

# Exits 0 if the repository is added.
added() { dnf5 copr list 2>/dev/null | grep -q "/$project\$"; }

# Prints the fingerprint of the project's signing key from the file $1.
fingerprint() {
  local home
  home=$(mktemp -d)
  GNUPGHOME=$home gpg --batch --quiet --show-keys --with-colons "$1" 2>/dev/null |
    awk -F: '$1 == "fpr" { print tolower($10); exit }'
  rm -rf "$home"
}

# Prints the id rpm knows the key with fingerprint $1 by, if it trusts it:
# the fingerprint, or its end in older rpm.
installed_key() {
  rpm -q gpg-pubkey --qf '%{version}\n' 2>/dev/null |
    awk -v f="$1" '{ n = length($1); if (n && substr(f, length(f) - n + 1) == $1) print $1 }'
}

# Stops rpm trusting the key rpm knows as $1.
untrust() {
  if rpmkeys --help 2>&1 | grep -q -- --delete; then
    fitout run -- sudo rpmkeys --delete "$1"
  else
    fitout run -- sudo rpm -e "gpg-pubkey-$1"
  fi
}
