package integration_test

// fakeTools are the external tools butze runs, by name. Setting FAKE_FAIL to a
// tool's name, or to "virsh-<command>", makes that tool fail.
var fakeTools = map[string]string{
	"virsh":    fakeVirsh,
	"qemu-img": fakeQemuImg,
	"nix":      fakeNix,
	"podman":   fakeContainerTool,
	"docker":   fakeContainerTool,
	"ssh":      "#!/bin/sh\nprintf '%s\\n' \"$@\"\n",
}

// fakeVirsh keeps each VM in a directory with the files xml, metadata, state
// and, if its guest agent is running, addresses. Its behavior was copied from
// the real virsh, e.g. that reading missing metadata succeeds without output.
//
// It only accepts the exact calls butze makes and fails for all others. If you
// change how butze calls virsh, check what the real virsh does, then adapt the
// matching case below.
const fakeVirsh = `#!/bin/sh
fail() {
	echo "error: $*" >&2
	exit 1
}
cd "$FAKE_VIRSH_DIR" || exit 1
namespace=https://lightjack.de/butze/virsh-metadata

command=$1
[ "$1" = "-q" ] && command=$2
[ "$FAKE_FAIL" = "virsh-$command" ] && fail "fake failure of $command"

# Calls that are not about an existing VM.
case "$*" in
"list --all --name")
	ls
	echo
	exit
	;;
"-q define /dev/stdin")
	xml=$(cat)
	name=$(echo "$xml" | sed -n 's:.*<name>\(.*\)</name>.*:\1:p')
	mkdir "$name" || fail "domain '$name' already exists"
	echo "$xml" > "$name/xml"
	echo "$xml" | sed -n '/<butze:vm/,/<\/butze:vm>/p' | sed 's/ xmlns:butze="[^"]*"//; s/butze://g' > "$name/metadata"
	echo "shut off" > "$name/state"
	exit
	;;
esac

# The name of the VM is the last argument, except for metadata.
for name in "$@"; do :; done
[ "$command" = metadata ] && name=$2
[ -d "$name" ] || fail "failed to get domain '$name'"
state=$(cat "$name/state")

case "$*" in
"metadata $name $namespace")
	cat "$name/metadata"
	;;
"metadata $name $namespace --key butze --config --set $8")
	echo "$8" > "$name/metadata"
	;;
"domstate $name")
	# The real virsh translates the state, depending on the locale.
	case "${LC_ALL:-${LC_MESSAGES:-$LANG}}:$state" in
	de_*:running) echo "laufend" ;;
	de_*:"shut off") echo "ausgeschaltet" ;;
	*) echo "$state" ;;
	esac
	echo
	;;
"domifaddr --source agent $name")
	[ -f "$name/addresses" ] || fail "Guest agent is not responding"
	cat "$name/addresses"
	;;
"start $name")
	[ "$state" = "shut off" ] || fail "Domain is already active"
	echo running > "$name/state"
	;;
"shutdown $name" | "destroy $name")
	[ "$state" = "shut off" ] && fail "domain is not running"
	echo "$command" > "$name/stopped-by"
	echo "shut off" > "$name/state"
	;;
"undefine --nvram $name")
	rm -r "$name"
	;;
"console $name")
	echo "console of $name"
	;;
*)
	fail "the fake virsh does not know this call: virsh $*"
	;;
esac
`

// fakeQemuImg writes a description of the disk instead of the disk.
const fakeQemuImg = `#!/bin/sh
if [ "$FAKE_FAIL" = qemu-img ]; then
	echo "fake failure of qemu-img" >&2
	exit 1
fi
shift
while [ "${1#-}" != "$1" ]; do
	[ "$1" = "-b" ] && backing=$2
	shift 2
done
if [ -n "$backing" ]; then
	[ -f "$backing" ] || exit 1
	echo "$2 overlay of $backing" > "$1"
else
	echo "empty disk of $2" > "$1"
fi
echo "Formatting '$1'"
`

// fakeNix puts a disk image into the directory given by --out-link. Like real
// builds, it writes to both stdout and stderr.
const fakeNix = `#!/bin/sh
echo "fake nix stdout"
echo "fake nix stderr" >&2
[ "$FAKE_FAIL" = nix ] && exit 1
while [ $# -gt 0 ]; do
	if [ "$1" = "--out-link" ]; then
		mkdir "$2" && echo "disk built by nix" > "$2/nixos-image.qcow2"
		exit
	fi
	shift
done
exit 1
`

// fakeContainerTool puts its arguments into the disk it creates in the directory
// mounted at /out, if the image source is mounted at /src.
const fakeContainerTool = `#!/bin/sh
echo "fake container stdout"
args="$(basename "$0") $*"
for arg in "$@"; do
	case "$arg" in
	*:/out) out=${arg%:/out} ;;
	*:/src:ro) src=${arg%:/src:ro} ;;
	esac
done
[ -f "$src/flake.nix" ] && echo "$args" > "$out/nixos.qcow2"
`
