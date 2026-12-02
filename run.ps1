# ./run                 run the debug build, building it first if it is missing
# ./run release         same with the release build (./run debug is the default)
# ./run [release] a b   pass a b to the program
# ./run '--' release    pass release to the program instead. pwsh drops a
#                       bare -- before the script sees it, so quote it.
# ./run test [flags]    go test ./..., flags such as -run Name narrow it down
$ErrorActionPreference = 'Stop'

$config = 'debug'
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
    } elseif ($arg -eq '--') {
        $skip++
        break
    } else {
        break
    }
    $skip++
}
$programArgs = @($args | Select-Object -Skip $skip)

$exe = "bin/$config/j"
if ($IsWindows) {
    $exe += '.exe'
}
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
