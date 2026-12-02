# ./run                 run the debug build, building it first if it is missing
# ./run release         same with the release build (./run debug is the default)
# ./run [release] a b   pass a b to the program
# ./run '--' release    pass release to the program instead. pwsh drops a
#                       bare -- before the script sees it, so quote it.
# ./run test [flags]    go test ./..., flags such as -run Name narrow it down
# ./run bench           build release, then time it with hyperfine
# ./run profile [a b]   build release, then record it with samply, which
#                       opens the profile in the browser
#
# bench and profile write into results/, named by date, machine and verb.
$ErrorActionPreference = 'Stop'

# Prints a command, then runs it. Commands print to stderr, which keeps the
# program's own output clean.
function Run {
    [Console]::Error.WriteLine("$args")
    # Always an array: one argument such as --test, splatted as a single value,
    # reached the command as nothing at all
    $command = $args[0]
    $arguments = @($args | Select-Object -Skip 1)
    & $command @arguments
    exit $LASTEXITCODE
}

# Need <tool> <url>: stops when the tool for $verb is not installed
function Need($tool, $url) {
    if (-not (Get-Command $tool -ErrorAction Ignore)) {
        [Console]::Error.WriteLine("./run $verb needs $tool, see $url")
        exit 1
    }
}

# Empty until given, so bench and profile can refuse an explicit debug
$config = ''
$verb = ''
$skip = 0
foreach ($arg in $args) {
    # Case-sensitive like the sh script
    if ($arg -ceq 'debug' -or $arg -ceq 'release') {
        $config = $arg
    } elseif ($arg -ceq 'test') {
        $testArgs = @($args | Select-Object -Skip ($skip + 1))
        [Console]::Error.WriteLine("go test ./... $testArgs")
        go test ./... @testArgs
        exit $LASTEXITCODE
    } elseif ($arg -ceq 'bench' -or $arg -ceq 'profile') {
        $verb = $arg
        $skip++
        break
    } elseif ($arg -eq '--') {
        $skip++
        break
    } else {
        break
    }
    $skip++
}
$programArgs = @($args | Select-Object -Skip $skip)

$ext = if ($IsWindows) { '.exe' } else { '' }

if ($verb) {
    if ($config -ceq 'debug') {
        [Console]::Error.WriteLine("./run $verb always uses the release build")
        exit 1
    }
    if ($verb -ceq 'bench' -and $programArgs.Count) {
        [Console]::Error.WriteLine('./run bench takes no program arguments, run hyperfine yourself for those')
        exit 1
    }
    if ($verb -ceq 'bench') {
        Need hyperfine https://github.com/sharkdp/hyperfine
    } else {
        Need samply https://github.com/mstange/samply
    }
    # Always, a stale binary would measure old code
    ./build.ps1 release | ForEach-Object { [Console]::Error.WriteLine($_) }
    if ($LASTEXITCODE) {
        exit $LASTEXITCODE
    }
    $exe = "bin/release/j$ext"
    $machine = ([Environment]::MachineName -split '\.')[0]
    $out = "results/$(Get-Date -Format "yyyy-MM-dd'T'HHmmss")-$machine-$verb"
    New-Item -ItemType Directory -Force results | Out-Null
    if ($verb -ceq 'bench') {
        # -N runs the program without a shell, which would add its own startup
        Run hyperfine -N --warmup 3 --export-json "$out.json" `
            --export-markdown "$out.md" $exe
    }
    [Console]::Error.WriteLine("samply record -o $out.json -- ./$exe $programArgs")
    # Quoted, some pwsh versions drop a bare -- even before a native command
    samply record -o "$out.json" '--' "./$exe" @programArgs
    exit $LASTEXITCODE
}

if (-not $config) {
    $config = 'debug'
}
$exe = "bin/$config/j$ext"
if (-not (Test-Path $exe)) {
    # stderr, so a first run's build log does not mix with the program's output
    ./build.ps1 $config | ForEach-Object { [Console]::Error.WriteLine($_) }
    if ($LASTEXITCODE) {
        exit $LASTEXITCODE
    }
}
[Console]::Error.WriteLine("$exe $programArgs")
& "./$exe" @programArgs
exit $LASTEXITCODE
