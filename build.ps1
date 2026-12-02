# ./build           debug build into bin/debug, optimizations off for debuggers
# ./build release   optimized build into bin/release. It keeps its symbols,
#                   so profilers can name functions.
# ./build clean     remove bin
$ErrorActionPreference = 'Stop'

function Usage {
    [Console]::Error.WriteLine('usage: ./build [debug | release | clean]')
    exit 2
}

# Prints a command, quoting arguments with spaces, then runs it. pwsh does not
# stop on a failing native command, so the exit code is checked here. Commands
# print to stderr, which keeps the program's own output clean.
function Run {
    # Always an array: one argument such as --test, splatted as a single value,
    # reached the command as nothing at all
    $command = $args[0]
    $arguments = @($args | Select-Object -Skip 1)
    $line = ($args | ForEach-Object { if ("$_".Contains(' ')) { "'$_'" } else { "$_" } }) -join ' '
    [Console]::Error.WriteLine($line)
    & $command @arguments
    if ($LASTEXITCODE) {
        exit $LASTEXITCODE
    }
}

$exe = 'j'
if ($IsWindows) {
    $exe += '.exe'
}

if ($args.Count -gt 1) {
    Usage
}
$config = if ($args.Count) { $args[0] } else { 'debug' }
# Case-sensitive like the sh script, bin/Release is not bin/release on Linux
switch -CaseSensitive ($config) {
    'debug' {
        Run go build '-gcflags=all=-N -l' -o "bin/debug/$exe" .
    }
    'release' {
        Run go build -trimpath -o "bin/release/$exe" .
    }
    'clean' {
        if (Test-Path bin) {
            [Console]::Error.WriteLine('Remove-Item -Recurse bin')
            Remove-Item -Recurse -Force bin
        }
    }
    default {
        Usage
    }
}
