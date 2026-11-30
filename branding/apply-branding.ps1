param(
    [string]$AppDir = '.'
)

$ErrorActionPreference = 'Stop'
$AppDir = (Resolve-Path $AppDir).Path
$Repo = Split-Path $PSScriptRoot -Parent

$brand = Join-Path $Repo 'web/overrides/src/assets/brand'
$brandTarget = Join-Path $AppDir 'src/assets/brand'
New-Item -ItemType Directory -Force $brandTarget | Out-Null
Get-ChildItem $brand -File | Copy-Item -Destination $brandTarget -Force

$extension = Join-Path $Repo 'extension/overrides/src/assets/target/extension'
$extensionTarget = Join-Path $AppDir 'src/assets/target/extension'
New-Item -ItemType Directory -Force $extensionTarget | Out-Null
foreach ($name in @(
    'action.svg',
    'action_chrome_16.png',
    'action_chrome_24.png',
    'action_chrome_32.png',
    'icon_16.png',
    'icon_32.png',
    'icon_48.png',
    'icon_128.png'
)) {
    Copy-Item (Join-Path $extension $name) (Join-Path $extensionTarget $name) -Force
}

$welcomeSource = Join-Path $extension 'welcome/logo-icon.webp'
$welcomeTarget = Join-Path $extensionTarget 'welcome'
New-Item -ItemType Directory -Force $welcomeTarget | Out-Null
Copy-Item $welcomeSource (Join-Path $welcomeTarget 'logo-icon.webp') -Force

# Upstream has a few title/brand strings in build configs as well as src.
$roots = @((Join-Path $AppDir 'src'), (Join-Path $AppDir 'build'))
foreach ($root in $roots) {
    Get-ChildItem $root -Recurse -File |
        Where-Object { $_.Extension -in @('.js', '.json', '.html', '.ejs') } |
        ForEach-Object {
            $text = [IO.File]::ReadAllText($_.FullName)
            $next = $text.Replace('Raindrop.io', 'Boond')
            $next = [regex]::Replace($next, '\bRaindrop\b', 'Boond')
            if ($next -ne $text) {
                [IO.File]::WriteAllText($_.FullName, $next, [Text.UTF8Encoding]::new($false))
            }
        }
}

Write-Host "Applied Boond branding to $AppDir"
