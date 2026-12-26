$framesDir = Join-Path $PSScriptRoot "frames"
New-Item -ItemType Directory -Force -Path $framesDir | Out-Null

$baseUrl = "https://raw.githubusercontent.com/hugomd/parrot.live/master/frames"

for ($i = 0; $i -lt 10; $i++) {
    $url = "$baseUrl/$i.txt"
    $out = Join-Path $framesDir "$i.txt"
    Write-Host "Downloading frame $i..." -ForegroundColor Cyan
    Invoke-WebRequest -Uri $url -OutFile $out -UseBasicParsing
}

Write-Host "Done! Saved 10 frames to $framesDir" -ForegroundColor Green
