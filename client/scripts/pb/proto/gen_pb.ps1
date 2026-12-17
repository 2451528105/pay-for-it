$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

$protos = @(Get-ChildItem -Filter *.proto | ForEach-Object { $_.Name })
if (-not $protos) {
    throw "当前目录下没有 .proto"
}

protoc --gdscript_out=.. @protos