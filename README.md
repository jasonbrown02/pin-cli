# pin

A tiny CLI tool to pin things in your terminal. Save passwords, steps, notes — anything you keep scrolling back to find.

## Install

```bash
go install github.com/jasonbrown/pin-cli@latest
```

Then rename the binary (optional):

```bash
mv $(go env GOPATH)/bin/pin-cli $(go env GOPATH)/bin/pin
```

Or clone and build:

```bash
git clone https://github.com/jasonbrown/pin-cli.git
cd pin-cli
go build -o pin .
mv pin /usr/local/bin/  # or anywhere on your PATH
```

## Usage

```
pin <text>          save a pin
pin list            show all pins
pin show <id>       print just the pin text (for piping)
pin rm <id>         remove a pin
pin clear           remove all pins
```

### Examples

```bash
pin deploy password is hunter2
pin Step 3: run the database migrations
pin check that port 8080 is free

pin                 # list all pins (same as pin list)
pin rm 2            # remove pin #2
pin show 1          # print raw text (useful for piping)
pin clear           # remove everything
```

## Storage

Pins are saved to `~/.pins.json`. That's it — one file, easy to back up or delete.

## License

MIT
