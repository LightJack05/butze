# bash completion for butze. Requires bash 4 or newer.
#
# Commands and flags are listed statically and must be kept in sync with
# cli/structure.go and completions/_butze. Machines, images and generations are
# queried from butze itself.

# All _butze_list_* functions print one name per line, or nothing on failure.

_butze_list_machines() {
    command butze machine list --names-only 2>/dev/null
}

_butze_list_images() {
    local out
    out=$(command butze image list 2>/dev/null) || return
    sed 1d <<<"$out" # header
}

# $1: image
_butze_list_generations() {
    local out
    [[ -n $1 ]] || return
    out=$(command butze generation list "$1" 2>/dev/null) || return
    sed 1d <<<"$out" | cut -d ' ' -f 1
}

# Prints the image a machine is based on. $1: machine
_butze_image_of() {
    [[ -n $1 ]] || return
    # The power state may contain spaces, so count columns from the end.
    command butze machine list --no-header 2>/dev/null |
        awk -v name="$1" '$1 == name { print $(NF - 1) }'
}

# Completes the current word from a list. $1: whitespace-separated candidates
_butze_reply() {
    mapfile -t COMPREPLY < <(compgen -W "$1" -- "$cur")
}

# Like _butze_reply, but leaves out names that were already given.
_butze_reply_unused() {
    local name used=" ${args[*]} " unused=()
    for name in $1; do
        [[ $used == *" $name "* ]] || unused+=("$name")
    done
    _butze_reply "${unused[*]}"
}

_butze() {
    local machine_cmds="create delete rm rebase start stop list ls ssh"
    local global_flags="--help --quiet --verbose"
    local words cur flag="" image="" args=() cmd="" w

    COMPREPLY=()

    # Split the line ourselves, as COMP_WORDS is also split at '=' and ':'.
    # Without -r, read handles backslash-escaped spaces.
    # shellcheck disable=SC2162
    read -a words <<<"${COMP_LINE:0:COMP_POINT}"
    [[ ${COMP_LINE:0:COMP_POINT} == *[[:space:]] ]] && words+=("")
    cur=${words[-1]}

    # Collect the positional arguments and --image from the completed words.
    # If flag is set after the loop, the current word is that flag's value.
    for w in "${words[@]:1:${#words[@]}-2}"; do
        if [[ -n $flag ]]; then
            [[ $flag == --image ]] && image=$w
            flag=""
            continue
        fi
        case $w in
            --image=*) image=${w#*=} ;;
            # Every flag that takes a value.
            --image | --generation | --hypervisor | --mount-provider | \
                --memory-mb | --cores | --data-disk-size-gb | \
                --root-disk-size-gb | --init | --dir-mounts | -m | --bridge | \
                --power-state | --user) flag=$w ;;
            -*) ;;
            *) args+=("$w") ;;
        esac
    done
    if [[ -z $flag && $cur == --*=* ]]; then
        flag=${cur%%=*}
        cur=${cur#*=}
    fi

    # Resolve the command. The machine commands also exist at the root.
    case ${args[0]} in
        machine | machines) cmd="machine" ;;
        image | images) cmd="image" ;;
        gen | generation | generations) cmd="generation" ;;
    esac
    [[ -n $cmd ]] && args=("${args[@]:1}")
    if [[ ${#args[@]} -gt 0 ]]; then
        [[ $cmd == machine ]] && cmd=""
        cmd="${cmd:+$cmd }${args[0]}"
        args=("${args[@]:1}")
    fi

    # Everything after the machine name is passed to ssh.
    [[ $cmd == ssh && ${#args[@]} -gt 0 ]] && return

    # Flag values
    case $flag in
        "") ;;
        --image) _butze_reply "$(_butze_list_images)" ;;
        --generation)
            # rebase defaults to the machine's current image.
            [[ -z $image && $cmd == rebase ]] && image=$(_butze_image_of "${args[0]}")
            _butze_reply "$(_butze_list_generations "$image")"
            ;;
        --hypervisor) _butze_reply "kvm hvf qemu" ;;
        --mount-provider) _butze_reply "virtiofs 9p" ;;
        --power-state) _butze_reply "on off" ;;
        --dir-mounts | -m)
            # Only the host path, i.e. the part before the first colon.
            if [[ $cur != *:* ]]; then
                compopt -o filenames
                mapfile -t COMPREPLY < <(compgen -d -- "$cur")
            fi
            ;;
    esac
    [[ -n $flag ]] && return

    # Flags
    if [[ $cur == -* ]]; then
        local flags=""
        case $cmd in
            create) flags="--image --generation --hypervisor --mount-provider
                --memory-mb --cores --data-disk-size-gb --root-disk-size-gb
                --init --dir-mounts --bridge" ;;
            delete | rm | stop) flags="--force" ;;
            rebase) flags="--image --generation --no-confirm" ;;
            start) flags="--wait" ;;
            list | ls) flags="--no-header --image --generation --power-state --names-only" ;;
            ssh) flags="--user" ;;
            "generation delete") flags="--no-confirm --all --unused" ;;
        esac
        _butze_reply "$flags $global_flags"
        return
    fi

    # Commands and positional arguments
    case $cmd in
        "") _butze_reply "$machine_cmds machine image generation" ;;
        machine) _butze_reply "$machine_cmds console" ;;
        image) _butze_reply "list build" ;;
        generation) _butze_reply "list delete" ;;
        delete | rm | rebase | start | stop) _butze_reply_unused "$(_butze_list_machines)" ;;
        ssh | console) [[ ${#args[@]} -eq 0 ]] && _butze_reply "$(_butze_list_machines)" ;;
        "image build") _butze_reply_unused "$(_butze_list_images)" ;;
        "generation list" | "generation delete")
            if [[ ${#args[@]} -eq 0 ]]; then
                _butze_reply "$(_butze_list_images)"
            elif [[ ${#args[@]} -eq 1 && $cmd == "generation delete" ]]; then
                _butze_reply "$(_butze_list_generations "${args[0]}")"
            fi
            ;;
    esac
}

complete -F _butze butze
