$ErrorActionPreference = "Stop"

$clientPbDir = $PSScriptRoot
$protoDir = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\server\internal\pb")).Path

$protos = @(Get-ChildItem -Path $protoDir -Filter *.proto | ForEach-Object { $_.Name })
if (-not $protos) {
    throw "服务端 proto 目录下没有 .proto: $protoDir"
}

Get-ChildItem -Path $clientPbDir -Filter *.pb.gd | Remove-Item
Get-ChildItem -Path $clientPbDir -Filter *.pb.gd.uid | Remove-Item

protoc -I $protoDir --gdscript_out=$clientPbDir @protos