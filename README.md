# stressless 🦢💥
**Termux-first API CLI** for people who want to talk to APIs without signing a peace treaty with the docs.

It’s not “yet another curl wrapper”.  
It’s a small black swan that shows up in your terminal and says:

> “Give me a baseURL. I’ll do the boring parts. If I guess wrong, you get receipts.”

## Install

### macOS/Linux (build from source)
```bash
git clone https://github.com/bspippi1337/stressless
cd stressless
bash scripts/install.sh
stressless doctor
```

### Termux (Android)
```bash
pkg update -y
pkg install -y git golang curl tar openssl
git clone https://github.com/bspippi1337/stressless
cd stressless
bash scripts/termux-install.sh
stressless doctor
```

### Homebrew (later, planned)
Once the tap exists:
```bash
brew tap bspippi1337/tap
brew install stressless
```

## Quickstart (speedrun)
```bash
stressless wizard github https://api.github.com
stressless auth set github bearer
stressless fetch -p github /users/octocat
stressless call  -p github GET /users/octocat --explain
```

## ANSI / eye-candy
- Auto when TTY
- Disable: `NO_COLOR=1 stressless doctor` or `stressless --no-color doctor`
- Quiet mode: `stressless --quiet doctor`
- Spinner demo: `stressless demo`

## Docs
- `docs/DESIGN.md`
- `docs/ROADMAP.md`
- `docs/TERMUX.md`
