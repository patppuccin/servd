#Requires -Version 5.1
# Setup script for servd development environment

param([switch]$Force)

# ==== Configuration =======================================

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$ToolsDir = ".\tools"
$StylesDir = ".\src\styles"

$HugoPath = "$ToolsDir\hugo.exe"
$TailwindPath = "$ToolsDir\tailwindcss.exe"
$DaisyUIPath = "$StylesDir\daisyui.mjs"
$DaisyUIThemePath = "$StylesDir\daisyui-theme.mjs"
$AppCSSPath = "$StylesDir\app.css"

$AppCSSTemplate = @'
@import "tailwindcss";

@source not "../tools/tailwindcss.exe";
@source not "./daisyui{,*}.mjs";

@plugin "./daisyui.mjs";
'@

# ==== Helper Functions ====================================

function Write-Log {
    param(
        [ValidateSet("INF", "WRN", "ERR")]$Level = "INF",
        [Parameter(Mandatory)][string]$Message
    )
    $colors = @{ INF = "Blue"; WRN = "Yellow"; ERR = "Red" }
    Write-Host "[SERVD SETUP] " -ForegroundColor DarkGray -NoNewline
    Write-Host "$Level " -ForegroundColor $colors[$Level] -NoNewline
    Write-Host $Message
}

function Get-GitHubAssetUrl {
    param(
        [Parameter(Mandatory)][string]$Repo,
        [Parameter(Mandatory)][string]$Pattern,
        [string]$Exclude = ""
    )
    $ProgressPreference = 'SilentlyContinue'
    try {
        $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
        $assets = $release.assets | Where-Object { 
            $_.name -match $Pattern -and ($Exclude -eq "" -or $_.name -notmatch $Exclude)
        }
        
        if (-not $assets) {
            throw "No asset matching '$Pattern' found in $Repo"
        }
        
        if ($assets.Count -gt 1) {
            Write-Log WRN "Multiple assets matched pattern '$Pattern', using first: $($assets[0].name)"
        }
        
        return $assets[0].browser_download_url
    }
    catch {
        Write-Log ERR "Failed to get asset URL from $Repo : $_"
        throw
    }
}

function Invoke-Download {
    param(
        [Parameter(Mandatory)][string]$Url,
        [Parameter(Mandatory)][string]$Path
    )
    $name = Split-Path $Path -Leaf

    if ((Test-Path $Path) -and -not $Force) {
        Write-Log INF "$name exists, skipping (-Force to overwrite)"
        return
    }
    if ((Test-Path $Path) -and $Force) { Write-Log WRN "Overwriting $name" }

    Write-Log INF "Downloading $name..."
    Invoke-WebRequest -Uri $Url -OutFile $Path -UseBasicParsing
    Write-Log INF "$name downloaded"
}

# ==== Entrypoint of the Script ============================

Write-Log INF "Setting up servd development environment"

# Create directories
New-Item -ItemType Directory -Path $ToolsDir -Force | Out-Null
New-Item -ItemType Directory -Path $StylesDir -Force | Out-Null

# Get download URLs from GitHub API
Write-Log INF "Fetching latest release information..."
$HugoURL = Get-GitHubAssetUrl -Repo "gohugoio/hugo" -Pattern "hugo_extended_.*_windows-amd64\.zip" -Exclude "withdeploy"
$TailwindURL = Get-GitHubAssetUrl -Repo "tailwindlabs/tailwindcss" -Pattern "tailwindcss-windows-x64\.exe"
$DaisyUIURL = Get-GitHubAssetUrl -Repo "saadeghi/daisyui" -Pattern "^daisyui\.mjs$"
$DaisyUIThemeURL = Get-GitHubAssetUrl -Repo "saadeghi/daisyui" -Pattern "^daisyui-theme\.mjs$"

# Download Hugo (needs extraction)
if ((Test-Path $HugoPath) -and -not $Force) {
    Write-Log INF "hugo.exe exists, skipping (-Force to overwrite)"
}
else {
    $hugoZip = "$ToolsDir\hugo.zip"
    Invoke-Download $HugoURL $hugoZip

    if (Test-Path $hugoZip) {
        Write-Log INF "Extracting Hugo..."
        Expand-Archive -Path $hugoZip -DestinationPath "$ToolsDir\hugo-temp" -Force
        
        # Find and move hugo.exe
        $extractedHugo = Get-ChildItem -Path "$ToolsDir\hugo-temp" -Filter "hugo.exe" -Recurse | Select-Object -First 1
        if ($extractedHugo) {
            Move-Item $extractedHugo.FullName $HugoPath -Force
            Write-Log INF "Hugo extracted"
        }
        
        # Cleanup
        Remove-Item $hugoZip -Force
        Remove-Item "$ToolsDir\hugo-temp" -Recurse -Force
    }
}

# Download other tools
Invoke-Download $TailwindURL $TailwindPath
Invoke-Download $DaisyUIURL $DaisyUIPath
Invoke-Download $DaisyUIThemeURL $DaisyUIThemePath

# Initialize app.css
if ((Test-Path $AppCSSPath) -and -not $Force) {
    Write-Log INF "app.css exists, skipping (-Force to overwrite)"
}
else {
    if ((Test-Path $AppCSSPath) -and $Force) { Write-Log WRN "Overwriting app.css" }
    Set-Content -Path $AppCSSPath -Value $AppCSSTemplate -NoNewline
    Write-Log INF "app.css initialized"
}

Write-Log INF "Setup complete"