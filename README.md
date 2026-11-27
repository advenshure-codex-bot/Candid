# Candid

Candid is a Go prototype for picking candid photographs from video. The current slice uses a generated video and two fixture responses. See [DESIGN.md](DESIGN.md) for the experiment plan.

From the project root, with Go 1.26 or newer, FFmpeg with `libx264`, and FFprobe on your path, run:

```sh
GOCACHE="$PWD/runs/go-cache" go run ./cmd/candid
```

Open the printed `runs/fixture-…/index.html` path in a browser. The run also contains a silent portrait clip, two sets of native resolution stills, and `manifest.json` with requested and actual frame times. Each command creates a fresh ignored run directory.

The synthetic source encodes known timing and rotation markers. The fixture responses are examples stored in the repository. The rubric lives in [skills/candid-selection/SKILL.md](skills/candid-selection/SKILL.md), and the run manifest records its hash.

Run the checks with:

```sh
GOCACHE="$PWD/runs/go-cache" go test ./...
```
