param(
    [switch]$AllowRaceSkip
)

$ErrorActionPreference = "Stop"

$env:GOTELEMETRY = "off"
$checkArguments = @("run", "./tools/check")
if ($AllowRaceSkip) {
    $checkArguments += "-skip-race"
}
& go @checkArguments
if ($LASTEXITCODE -ne 0) {
    throw "Repository core validation failed with exit code $LASTEXITCODE."
}
