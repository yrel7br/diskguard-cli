# diskguard-cli

Fail a command when a filesystem is too full. Point diskguard at a directory and give it a maximum used percentage.

```sh
go build -o diskguard .
./diskguard /var --max 85
```

Sample output when the mount is close to the limit:

```text
/var 86.4% used, over limit 85%
$ echo $?
1
```

## Install and build

The tool uses only the Go standard library, so a normal Go toolchain is enough:

```sh
git clone https://github.com/yrel7br/diskguard-cli.git
cd diskguard-cli
go build -o diskguard .
```

## What it checks

diskguard reads filesystem statistics for the mount that contains the target path. It compares used space against the requested limit and returns a non-zero status when the limit is exceeded. The check is deliberately simple so it can run before backups, log rotations, or package installs.

The target must be an existing directory. The limit must be greater than 0 and at most 100; the default is 85.

## Options

| Option | Default | Meaning |
| --- | --- | --- |
| `PATH` | none | Directory on the filesystem to inspect |
| `--max PERCENT` | `85` | Maximum used percentage before the command fails |
| `--max=PERCENT` | `85` | Same option in equals form |
| `-h`, `--help` | | Print usage and exit |

Flags can appear before or after the path:

```sh
diskguard /var --max 90
diskguard --max 90 /var
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Usage is at or below the limit |
| `1` | Usage is above the limit |
| `2` | Invalid arguments or a filesystem error |

Exit code `1` is the useful one in scripts. It means the guard ran correctly and found a full filesystem.

## Examples

Check a data mount before a backup:

```sh
diskguard /srv/data --max 80 || echo "backup skipped: disk too full"
```

Use a stricter threshold in a cron job:

```sh
diskguard /var --max 75 >/var/log/diskguard.out 2>&1
```

## How it works

The program parses the path and limit, calls `statfs` for the target directory, and calculates used space from total and available blocks. It prints a one-line result with one decimal place. No state is written and no files are created.

The available block count follows the filesystem view for an unprivileged process. Reserved blocks can therefore make the reported number differ slightly from tools that calculate from raw free blocks.

## Development

Run the tests with the standard library test runner:

```sh
go test ./...
```

## Limitations

The tool checks one path per invocation. It does not monitor continuously, send alerts, or delete files.

## License

MIT. See `LICENSE`.
