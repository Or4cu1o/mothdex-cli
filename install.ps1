<#
.SYNOPSIS
  Mothdex installer for Windows and RetroBat (Windows PowerShell 5.1 or PowerShell 7).

.DESCRIPTION
  Run it in one line, or download it, read it and run it (README "Install"; docs/adr/ADR-0003-pipe-install.md says
  what the checks below cover and what they cannot). Options after a download in one line:
    & ([scriptblock]::Create((irm <url>))) -NoGui

  It downloads only from https://github.com/Or4cu1o/mothdex-cli/releases (the base URL is fixed in this file), checks
  the zip's SHA-256 against checksums.txt of the same release (always), verifies the cosign signature of checksums.txt
  when cosign is installed (or `gh attestation verify` when gh is installed and logged in), and installs mothdex.exe.
  When the release lists a mothdex-gui_ archive for this machine it also installs mothdex-gui.exe and SDL2.dll, after
  proving that the GUI starts (`mothdex-gui.exe --probe`, run from the install folder with a minimal environment), and
  the licence notices in mothdex-licenses. Default location: %LocalAppData%\Programs\mothdex (per-user, not writable by
  other users). With RetroBat found and the GUI installed, a launcher (Mothdex.bat, a Port that runs mothdex-gui and nothing
  else) is written to <RetroBat>\roms\windows, but only when that folder is not writable by other users. See docs/contracts/cli/ports.md and
  docs/contracts/cli/release-artifacts.md.

.PARAMETER Version
  Release to install (X.Y.Z or vX.Y.Z; pre-releases only by naming them). Default: the release this installer came
  with, else the latest non-pre-release.
.PARAMETER RetroBatPath
  RetroBat folder (contains RetroBat.exe and retrobat.ini). Default: C:\RetroBat when RetroBat.exe is there.
.PARAMETER BinDir
  Install here instead of %LocalAppData%\Programs\mothdex. A folder outside %LocalAppData% gets an explicit ACL
  (current user, SYSTEM and Administrators full control; Users read and execute).
.PARAMETER Launcher
  Create the RetroBat launcher (the default). It is written only when the GUI is installed: a Port has no terminal to fall back to
  the text interface, so without the GUI no launcher is written and an existing one of ours is removed.
.PARAMETER NoLauncher
  Do not create or rewrite the launcher.
.PARAMETER Gui
  Install mothdex-gui when the release has one (the default).
.PARAMETER NoGui
  Install the CLI only; an installed mothdex-gui.exe and SDL2.dll are removed (upgrade).
.PARAMETER Alias
  Shortcut to create next to mothdex.exe (a hard link). Default: mdex, or mthd when mdex is taken. 2 to 16 characters,
  a-z 0-9 and -, starting with a letter.
.PARAMETER NoAlias
  Create no shortcut; one an earlier install created is removed.
.PARAMETER NoModifyPath
  Do not add the install folder to your user PATH; print the command to do it yourself. With -Uninstall, keep the entry.
.PARAMETER DryRun
  Download and verify, print what would be installed, leave nothing changed (the GUI check runs in an existing install folder and removes its staging file).
.PARAMETER Uninstall
  Remove the binaries, the licence notices, the launcher, the shortcut and the user PATH entry created by this installer.
#>
# The public parameter names are aliases: `Invoke-Expression` binds a param block into the caller's scope, where
# $Version or $BinDir would overwrite the user's own variables (T-110 TM-3).
[CmdletBinding()]
param(
  [Alias('Version')][string]$MothdexVersion = '',
  [Alias('RetroBatPath')][string]$MothdexRetroBatPath = '',
  [Alias('BinDir')][string]$MothdexBinDir = '',
  [Alias('Launcher')][switch]$MothdexLauncher,
  [Alias('NoLauncher')][switch]$MothdexNoLauncher,
  [Alias('Gui')][switch]$MothdexGui,
  [Alias('NoGui')][switch]$MothdexNoGui,
  [Alias('Alias')][string]$MothdexAlias = '',
  [Alias('NoAlias')][switch]$MothdexNoAlias,
  [Alias('NoModifyPath')][switch]$MothdexNoModifyPath,
  [Alias('DryRun')][switch]$MothdexDryRun,
  [Alias('Uninstall')][switch]$MothdexUninstall
)

# Everything runs in a child scope: when the text of this script is evaluated in the user's session, no strict mode,
# preference, function or variable stays behind, and nothing calls `exit` (T-110 TM-3). A truncated download leaves the
# block open, which is a parse error, so nothing runs (TM-1). Keep this file ASCII: Windows PowerShell 5.1 reads a file
# without a byte order mark, and a downloaded text, in a legacy code page.
& {
Set-StrictMode -Version 2.0
$ErrorActionPreference = 'Stop'
$Version = $MothdexVersion
$RetroBatPath = $MothdexRetroBatPath
$BinDir = $MothdexBinDir
$Launcher = $MothdexLauncher
$NoLauncher = $MothdexNoLauncher
$Gui = $MothdexGui
$NoGui = $MothdexNoGui
$Alias = $MothdexAlias
$NoAlias = $MothdexNoAlias
$NoModifyPath = $MothdexNoModifyPath
$DryRun = $MothdexDryRun
$Uninstall = $MothdexUninstall
$ProgressPreference = 'SilentlyContinue'

$Repo = 'Or4cu1o/mothdex-cli'
# The release this copy installs by default; empty in the repository, set in the published asset (stamp-installers.sh).
$StampedVersion = ''
if (-not $Version) { $Version = $StampedVersion }
$Base = "https://github.com/$Repo/releases"
$SignerIdentity = "https://github.com/$Repo/.github/workflows/release.yml@refs/tags/"
$OidcIssuer = 'https://token.actions.githubusercontent.com'
$MarkerV1 = 'rem mothdex-launcher v1'
$MarkerV2 = 'rem mothdex-launcher v2'
$Marker = 'rem mothdex-launcher v3'
$LauncherName = 'Mothdex.bat'
$LicensesName = 'mothdex-licenses'
# The notices this installer ships (T-70 IC-5): the only names ever removed from mothdex-licenses.
$NoticeNames = @('README.md', 'Handjet-OFL-1.1.txt', 'NotoSans-OFL-1.1.txt', 'SDL_GameControllerDB-zlib.txt', 'SDL2-zlib.txt', 'purego-Apache-2.0.txt', 'x-image-BSD-3-Clause.txt', 'go-modules-mothdex.txt', 'go-modules-mothdex-gui.txt')
$ProbeSeconds = 20
$RefreshUrl = 'http://127.0.0.1:1234/reloadgames'
$StateName = '.mothdex-install.json'
$LockName = '.mothdex-update.lock' # left by mothdex upgrade (update.md section 3)
$StateMaxBytes = 16384
$MaxPathLength = 32767
$AliasDefaults = @('mdex', 'mthd')
# shared by the functions below (a hashtable, so a child scope changes it without touching the user's session)
$State = @{ Failed = $false; LauncherWritten = $false; LauncherRemoved = $false; PathResult = ''; PathAdded = $false; FromCmd = $false; Alias = ''; AliasNew = '' }

function Fail([string]$Message) { throw "mothdex install: $Message" }

if ($Gui -and $NoGui) { Fail '-Gui and -NoGui cannot be used together' }
if ($Launcher -and $NoLauncher) { Fail '-Launcher and -NoLauncher cannot be used together' }
if ($Alias -and $NoAlias) { Fail '-Alias and -NoAlias cannot be used together' }

# Only URLs built from $Base are ever downloaded.
function Get-Remote([string]$Url, [string]$Dest) {
  if (-not $Url.StartsWith("$Base/", [StringComparison]::Ordinal)) { Fail "refusing to download $Url" }
  try {
    # add TLS 1.2 to an explicit list only; 0 means the system chooses, which already includes it (TM-3)
    if ([int][Net.ServicePointManager]::SecurityProtocol -ne 0) {
      [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    }
  } catch { }
  $response = Invoke-WebRequest -Uri $Url -OutFile $Dest -UseBasicParsing -MaximumRedirection 5 -PassThru
  # Windows PowerShell 5.1 can follow an https to http redirect: check where the file really came from.
  $final = $null
  $inner = $response.BaseResponse
  if ($inner) {
    if ($inner.PSObject.Properties['ResponseUri']) { $final = $inner.ResponseUri }
    elseif ($inner.PSObject.Properties['RequestMessage'] -and $inner.RequestMessage) { $final = $inner.RequestMessage.RequestUri }
  }
  # Fail closed: an unreadable final address is refused like a non-https one.
  if ((-not $final) -or ($final.Scheme -ne 'https')) {
    Remove-Item -LiteralPath $Dest -Force -ErrorAction SilentlyContinue
    if ($final) { Fail "refusing $Url : it was redirected to $final, which is not https" }
    Fail "refusing $Url : the final address of the download could not be read"
  }
}

function Test-Version([string]$Value) { return $Value -match '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z][0-9A-Za-z.-]*)?$' }

# A file name taken from an archive (T-70 IC-4, IC-5): plain characters only, never '.' or '..'.
function Test-SafeName([string]$Name) {
  return ($Name -cmatch '^[A-Za-z0-9._-]+\z') -and ($Name -ne '.') -and ($Name -ne '..')
}

# Absolute drive path of only letters, digits, space and _ \ . : ( ) + - (TH-30): safe inside the quoted .bat line.
function Test-LauncherPath([string]$Path) {
  return ($Path -match '^[A-Za-z]:\\[A-Za-z0-9 _\\.:()+-]+$') -and ($Path -notmatch '(^|\\)\.\.(\\|$)')
}

function Test-ReparsePoint([string]$Path) {
  $item = Get-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
  return ($null -ne $item) -and (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0)
}

# BinDir must be an absolute drive path without '..' segments; returns the normalized full path (TH-31).
function Resolve-BinDir([string]$Path) {
  if (($Path -notmatch '^[A-Za-z]:\\') -or ($Path -match '(^|[\\/])\.\.([\\/]|$)') -or ($Path.IndexOfAny([IO.Path]::GetInvalidPathChars()) -ge 0)) {
    Fail "BinDir '$Path' is not allowed: use an absolute drive path without '..'"
  }
  return [IO.Path]::GetFullPath($Path).TrimEnd('\')
}

function Test-UnderPath([string]$Path, [string]$Parent) {
  return ($Path.TrimEnd('\') + '\').StartsWith($Parent.TrimEnd('\') + '\', [StringComparison]::OrdinalIgnoreCase)
}

# An existing folder outside %LocalAppData% is used only if its owner is this user, Administrators, SYSTEM or
# TrustedInstaller and no other principal can write to it (TH-31). It is verified, never rewritten. The same rule
# decides whether the launcher folder can be used (T-70 IC-7).
function Test-FolderTrusted([string]$Dir) {
  $me = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
  $trusted = @($me, 'S-1-5-18', 'S-1-5-32-544', 'S-1-3-0', 'S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464')
  $acl = Get-Acl -LiteralPath $Dir
  if ($trusted -notcontains $acl.GetOwner([Security.Principal.SecurityIdentifier]).Value) { return $false }
  # WriteData, AppendData, DeleteSubdirectoriesAndFiles, Delete, ChangePermissions, TakeOwnership, GenericAll, GenericWrite
  $writeMask = 0x2 -bor 0x4 -bor 0x40 -bor 0x10000 -bor 0x40000 -bor 0x80000 -bor 0x10000000 -bor 0x40000000
  foreach ($rule in $acl.GetAccessRules($true, $true, [Security.Principal.SecurityIdentifier])) {
    if ($rule.AccessControlType -ne 'Allow') { continue }
    if ($trusted -contains $rule.IdentityReference.Value) { continue }
    if (([int]$rule.FileSystemRights -band $writeMask) -ne 0) { return $false }
  }
  return $true
}

function Get-TargetArch {
  $arch = $env:PROCESSOR_ARCHITEW6432
  if (-not $arch) { $arch = $env:PROCESSOR_ARCHITECTURE }
  switch ($arch) {
    'AMD64' { return 'amd64' }
    'ARM64' { return 'arm64' }
    default { Fail "unsupported system: windows/$arch (only amd64 and arm64 are built)" }
  }
}

function Find-RetroBat {
  if ($RetroBatPath) {
    if ((Test-Path -LiteralPath (Join-Path $RetroBatPath 'RetroBat.exe')) -and
        (Test-Path -LiteralPath (Join-Path $RetroBatPath 'retrobat.ini'))) { return $RetroBatPath.TrimEnd('\') }
    Fail "$RetroBatPath does not contain RetroBat.exe and retrobat.ini"
  }
  if (Test-Path -LiteralPath 'C:\RetroBat\RetroBat.exe') { return 'C:\RetroBat' }
  return ''
}

# Explicit ACL for a folder outside %LocalAppData% (TH-31): no inherited write for other users.
function Protect-Folder([string]$Dir) {
  $me = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
  & icacls.exe $Dir /inheritance:r /grant:r "*${me}:(OI)(CI)F" '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX' | Out-Null
  if ($LASTEXITCODE -ne 0) { Fail "could not set the ACL on $Dir; nothing was installed" }
}

function Get-ExpectedHash([string]$ChecksumsFile, [string]$Name) {
  $found = @()
  foreach ($line in Get-Content -LiteralPath $ChecksumsFile) {
    if ($line -match '^([0-9a-fA-F]{64})\s+\*?(\S+)\s*$' -and $Matches[2] -ceq $Name) { $found += $Matches[1].ToLowerInvariant() }
  }
  if ($found.Count -ne 1) { Fail "checksums.txt has no single valid SHA-256 line for $Name" }
  return $found[0]
}

# How many lines of the verified checksums.txt name the archive (T-70 IC-3).
function Get-ListedCount([string]$ChecksumsFile, [string]$Name) {
  $count = 0
  foreach ($line in Get-Content -LiteralPath $ChecksumsFile) {
    if ($line -match '^[0-9a-fA-F]{64}\s+\*?(\S+)\s*$' -and $Matches[1] -ceq $Name) { $count++ }
  }
  return $count
}

function Assert-ArchiveHash([string]$File, [string]$ChecksumsFile, [string]$Name) {
  $want = Get-ExpectedHash $ChecksumsFile $Name
  $have = (Get-FileHash -LiteralPath $File -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($have -ne $want) { Fail "SHA-256 mismatch for ${Name}: nothing was installed" }
}

# Runs a native tool and returns its exit code and combined output. Windows PowerShell 5.1 turns native stderr into
# a terminating error under $ErrorActionPreference = 'Stop', so the preference is relaxed only around the call.
function Invoke-Native([string]$Exe, [string[]]$Arguments) {
  $previous = $ErrorActionPreference
  $ErrorActionPreference = 'Continue'
  try {
    $text = (& $Exe @Arguments 2>&1 | ForEach-Object { "$_" }) -join "`n"
    return [pscustomobject]@{ Code = $LASTEXITCODE; Output = $text }
  } finally { $ErrorActionPreference = $previous }
}

function Test-Signature([string]$Url, [string]$Tag, [string]$Dir, [string]$ZipPath) {
  if (Get-Command cosign -ErrorAction SilentlyContinue) {
    $bundle = Join-Path $Dir 'checksums.txt.sigstore.json'
    try { Get-Remote "$Url/checksums.txt.sigstore.json" $bundle } catch { Fail 'cosign is installed but the signature bundle could not be downloaded' }
    $r = Invoke-Native 'cosign' @('verify-blob', '--bundle', $bundle, '--certificate-identity', "$SignerIdentity$Tag", '--certificate-oidc-issuer', $OidcIssuer, (Join-Path $Dir 'checksums.txt'))
    if ($r.Code -ne 0) { Fail "cosign signature verification failed: $($r.Output)" }
    return 'cosign signature verified'
  }
  if (Get-Command gh -ErrorAction SilentlyContinue) {
    if ((Invoke-Native 'gh' @('auth', 'status')).Code -eq 0) {
      $r = Invoke-Native 'gh' @('attestation', 'verify', $ZipPath, '--repo', $Repo, '--signer-workflow', "$Repo/.github/workflows/release.yml", '--source-ref', "refs/tags/$Tag")
      if ($r.Code -ne 0) { Fail "gh attestation verification failed: $($r.Output)" }
      return 'GitHub attestation verified'
    }
  }
  return 'signature not checked (cosign or a logged-in gh not found); SHA-256 only'
}

# Reads only the entry named exactly mothdex.exe (no path, so nothing can be extracted elsewhere).
function Expand-Binary([string]$Zip, [string]$Dest) {
  Add-Type -AssemblyName System.IO.Compression.FileSystem
  $archive = [IO.Compression.ZipFile]::OpenRead($Zip)
  try {
    $entry = $archive.Entries | Where-Object { $_.FullName -ceq 'mothdex.exe' } | Select-Object -First 1
    if (-not $entry) { Fail 'the archive does not contain mothdex.exe at its root' }
    $in = $entry.Open()
    try {
      $out = [IO.File]::Open($Dest, [IO.FileMode]::Create, [IO.FileAccess]::Write)
      try { $in.CopyTo($out) } finally { $out.Dispose() }
    } finally { $in.Dispose() }
  } finally { $archive.Dispose() }
}

# T-70 IC-4: only members with a known name are accepted, each is written by exact name (never ExtractToDirectory)
# and must be a regular file. Returns the names of the THIRD_PARTY notices.
function Expand-GuiArchive([string]$Zip, [string]$ZipName, [string]$Dest) {
  Add-Type -AssemblyName System.IO.Compression.FileSystem
  $archive = [IO.Compression.ZipFile]::OpenRead($Zip)
  try {
    $wanted = New-Object System.Collections.ArrayList
    $haveExe = $false
    $haveDll = $false
    foreach ($entry in $archive.Entries) {
      $name = $entry.FullName
      if ($name -ceq 'mothdex-gui.exe') { $haveExe = $true; [void]$wanted.Add(@($entry, 'mothdex-gui.exe')); continue }
      if ($name -ceq 'SDL2.dll') { $haveDll = $true; [void]$wanted.Add(@($entry, 'SDL2.dll')); continue }
      if (@('LICENSE', 'README.md', 'CHANGELOG.md', 'THIRD_PARTY/') -ccontains $name) { continue }
      if ($name.StartsWith('THIRD_PARTY/', [StringComparison]::Ordinal)) {
        $base = $name.Substring(12)
        if (-not (Test-SafeName $base)) { Fail "$ZipName has an unsafe member name: nothing was installed" }
        if ($NoticeNames -cnotcontains $base) { Fail "$ZipName has a THIRD_PARTY member this installer does not know ($base): nothing was installed. This installer may be older than the release: fetch install.ps1 from the release tag (raw.githubusercontent.com/$Repo/<tag>/install.ps1)" }
        [void]$wanted.Add(@($entry, ('THIRD_PARTY\' + $base))); continue
      }
      Fail "$ZipName has an unexpected member: nothing was installed"
    }
    if (-not $haveExe) { Fail "$ZipName does not contain mothdex-gui.exe" }
    if (-not $haveDll) { Fail "$ZipName does not contain SDL2.dll" }
    $notices = @()
    foreach ($pair in $wanted) {
      $entry = $pair[0]
      $relative = $pair[1]
      # a link stored in a zip carries a Unix file type in the high bits of the external attributes
      if ((([int]$entry.ExternalAttributes -shr 16) -band 0xF000) -eq 0xA000) { Fail "$ZipName`: $relative is not a regular file" }
      $target = Join-Path $Dest $relative
      $parent = Split-Path -Parent $target
      if (-not (Test-Path -LiteralPath $parent)) { New-Item -ItemType Directory -Path $parent | Out-Null }
      $in = $entry.Open()
      try {
        $out = [IO.File]::Open($target, [IO.FileMode]::Create, [IO.FileAccess]::Write)
        try { $in.CopyTo($out) } finally { $out.Dispose() }
      } finally { $in.Dispose() }
      $item = Get-Item -LiteralPath $target -Force
      if ($item.PSIsContainer -or (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0)) { Fail "$ZipName`: $relative is not a regular file" }
      if ($relative.StartsWith('THIRD_PARTY\')) { $notices += $relative.Substring(12) }
    }
    return $notices
  } finally { $archive.Dispose() }
}

# T-70 IC-1, IC-10: the staged mothdex-gui.exe is run with an environment of only SystemRoot, PATH (System32) and
# TEMP, and a time bound. Exit 0 is eligible; a timeout is not eligible; anything else is a probe failure.
function Invoke-GuiProbe([string]$Exe) {
  $psi = New-Object Diagnostics.ProcessStartInfo
  $psi.FileName = $Exe
  $psi.Arguments = '--probe'
  $psi.UseShellExecute = $false
  $psi.RedirectStandardOutput = $true
  $psi.RedirectStandardError = $true
  $psi.CreateNoWindow = $true
  $psi.WorkingDirectory = [IO.Path]::GetDirectoryName($Exe)
  $psi.EnvironmentVariables.Clear()
  $psi.EnvironmentVariables['SystemRoot'] = $env:SystemRoot
  $psi.EnvironmentVariables['PATH'] = Join-Path $env:SystemRoot 'System32'
  $psi.EnvironmentVariables['TEMP'] = [IO.Path]::GetTempPath().TrimEnd('\')
  try {
    $process = [Diagnostics.Process]::Start($psi)
  } catch {
    return [pscustomobject]@{ Verdict = 'error'; Code = -1; Message = 'the program could not be started' }
  }
  try {
    $stdout = $process.StandardOutput.ReadToEndAsync()
    $stderr = $process.StandardError.ReadToEndAsync()
    if (-not $process.WaitForExit($ProbeSeconds * 1000)) {
      try { $process.Kill() } catch { }
      [void]$process.WaitForExit(5000)   # the staged exe stays locked until the process is really gone
      return [pscustomobject]@{ Verdict = 'not-eligible'; Code = 124; Message = "the probe did not finish within $ProbeSeconds seconds" }
    }
    $process.WaitForExit()
    $text = ($stdout.Result + "`n" + $stderr.Result).Trim()
    $first = ($text -split "`r?`n")[0]
    $first = $first -replace '[\x00-\x1f\x7f]', ''
    if ($first.Length -gt 200) { $first = $first.Substring(0, 200) }
    if ($process.ExitCode -eq 0) { return [pscustomobject]@{ Verdict = 'eligible'; Code = 0; Message = $first } }
    return [pscustomobject]@{ Verdict = 'error'; Code = $process.ExitCode; Message = $first }
  } finally { $process.Dispose() }
}

# T-70 IC-2: the GUI and its SDL2.dll are staged in a folder inside BinDir (already proven trusted), probed there and
# moved into place on success. The staging folder is always removed.
function Install-Gui([string]$GuiStage, [string]$BinDirPath, [bool]$Move) {
  $stage = Join-Path $BinDirPath ".mothdex-gui.new.$PID"
  New-Item -ItemType Directory -Path $stage | Out-Null
  try {
    Copy-Item -LiteralPath (Join-Path $GuiStage 'mothdex-gui.exe') -Destination (Join-Path $stage 'mothdex-gui.exe')
    Copy-Item -LiteralPath (Join-Path $GuiStage 'SDL2.dll') -Destination (Join-Path $stage 'SDL2.dll')
    $result = Invoke-GuiProbe (Join-Path $stage 'mothdex-gui.exe')
    if ($result.Verdict -eq 'eligible' -and $Move) {
      Move-Item -LiteralPath (Join-Path $stage 'SDL2.dll') -Destination (Join-Path $BinDirPath 'SDL2.dll') -Force
      Move-Item -LiteralPath (Join-Path $stage 'mothdex-gui.exe') -Destination (Join-Path $BinDirPath 'mothdex-gui.exe') -Force
    }
    return $result
  } finally {
    # a few tries: antivirus or a process that has just been killed can hold the files for a moment
    for ($try = 0; $try -lt 10; $try++) {
      foreach ($name in 'mothdex-gui.exe', 'SDL2.dll') { Remove-Item -LiteralPath (Join-Path $stage $name) -Force -ErrorAction SilentlyContinue }
      try { [IO.Directory]::Delete($stage, $false); break } catch { Start-Sleep -Milliseconds 300 }
    }
    if (Test-Path -LiteralPath $stage) { Write-Warning "could not remove the staging folder $stage" }
  }
}

# T-70 IC-5: removes the regular files named like a notice this installer ships from a licences folder, then the folder itself
# if it is empty: no recursive delete, no link followed, anything else is kept.
function Remove-Licenses([string]$Dir, [bool]$Quiet) {
  if (Test-ReparsePoint $Dir) { if (-not $Quiet) { Write-Warning "not touching ${Dir}: it is a link" }; return }
  if (-not (Test-Path -LiteralPath $Dir -PathType Container)) { return }
  foreach ($item in @(Get-ChildItem -LiteralPath $Dir -Force)) {
    if ((-not $item.PSIsContainer) -and (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -eq 0) -and ($NoticeNames -ccontains $item.Name)) {
      $item.Attributes = [IO.FileAttributes]::Normal
      Remove-Item -LiteralPath $item.FullName -Force
    } elseif (-not $Quiet) { Write-Warning "keeping $($item.FullName): this installer did not write it" }
  }
  try { [IO.Directory]::Delete($Dir, $false) } catch { if (-not $Quiet) { Write-Warning "kept ${Dir}: it holds files this installer did not write" } }
}

# True when every entry of the licences folder is a regular file named like a notice this installer ships.
function Test-LicensesReplaceable([string]$Dir) {
  foreach ($item in @(Get-ChildItem -LiteralPath $Dir -Force)) {
    if ($item.PSIsContainer -or (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) -or ($NoticeNames -cnotcontains $item.Name)) { return $false }
  }
  return $true
}

# Temp folder plus rename; read-only files; never through a link (T-70 IC-5). An existing folder is checked as a whole
# before anything in it is removed (update.md section 4).
function Install-Licenses([string]$GuiStage, [string[]]$Names, [string]$BinDirPath) {
  if ($Names.Count -eq 0) { Write-Warning 'the GUI archive carries no THIRD_PARTY notices'; return }
  $dest = Join-Path $BinDirPath $LicensesName
  if ((Test-ReparsePoint $dest) -or ((Test-Path -LiteralPath $dest) -and -not (Test-Path -LiteralPath $dest -PathType Container))) {
    Write-Warning "refusing ${dest}: it is a link or not a folder; licence notices not installed"; return
  }
  if ((Test-Path -LiteralPath $dest) -and -not (Test-LicensesReplaceable $dest)) {
    Write-Warning "kept ${dest}: it holds files this installer did not write; licence notices not updated"; return
  }
  $tmp = Join-Path $BinDirPath ".$LicensesName.new.$PID"
  New-Item -ItemType Directory -Path $tmp | Out-Null
  try {
    foreach ($name in $Names) {
      $file = Join-Path $tmp $name
      Copy-Item -LiteralPath (Join-Path $GuiStage "THIRD_PARTY\$name") -Destination $file
      (Get-Item -LiteralPath $file).IsReadOnly = $true
    }
    if (Test-Path -LiteralPath $dest) { Remove-Licenses $dest $true }
    if (Test-Path -LiteralPath $dest) { Write-Warning "kept ${dest}: it holds files this installer did not write; licence notices not updated"; return }
    Move-Item -LiteralPath $tmp -Destination $dest
  } finally {
    if (Test-Path -LiteralPath $tmp) { Remove-Licenses $tmp $true }
  }
}

# Whenever this release's GUI is not installed (-NoGui, not listed, not eligible, probe error) the GUI files of an earlier
# install go too: the launcher must not start an older GUI next to this CLI, or one the probe just showed cannot start.
# SDL2.dll is ours only next to our mothdex-gui.exe.
function Remove-GuiFiles([string]$BinDirPath, [string]$Why, [bool]$Dry) {
  $gui = Join-Path $BinDirPath 'mothdex-gui.exe'
  if (Test-Path -LiteralPath $gui) {
    if ($Dry) { Write-Output "Would remove $gui and SDL2.dll ($Why)" } else {
      Remove-Item -LiteralPath $gui -Force
      $dll = Join-Path $BinDirPath 'SDL2.dll'
      if (Test-Path -LiteralPath $dll) { Remove-Item -LiteralPath $dll -Force }
      Write-Output "Removed $gui and SDL2.dll ($Why)"
    }
  }
  $notices = Join-Path $BinDirPath $LicensesName
  if ((Test-Path -LiteralPath $notices) -or (Test-ReparsePoint $notices)) {
    if ($Dry) { Write-Output "Would remove $notices ($Why)" } else { Remove-Licenses $notices $false }
  }
}

function Test-HasMarker([string]$Path) {
  if (Test-ReparsePoint $Path) { return $false }
  foreach ($line in Get-Content -LiteralPath $Path -ErrorAction SilentlyContinue) { if (($line -ceq $Marker) -or ($line -ceq $MarkerV2) -or ($line -ceq $MarkerV1)) { return $true } }
  return $false
}

# Fixed template (marker v2); only the validated absolute path varies. No argument forwarding (T-70 IC-6). Atomic; never
# overwrites a file without a marker; written only into a folder other users cannot write to (T-70 IC-7).
function Install-Launcher([string]$LauncherDir, [string]$BinDirPath) {
  $target = Join-Path $LauncherDir $LauncherName
  if ((Test-Path -LiteralPath $target) -and -not (Test-HasMarker $target)) {
    Write-Warning "keeping existing ${target}: it was not created by this installer"; return
  }
  if (-not (Test-LauncherPath $BinDirPath)) {
    Write-Warning "the install path '$BinDirPath' has characters not allowed in a launcher: launcher skipped (use -BinDir with a plain path)"; return
  }
  if (-not (Test-Path -LiteralPath $LauncherDir)) { New-Item -ItemType Directory -Path $LauncherDir | Out-Null }
  if ((Test-ReparsePoint $LauncherDir) -or (-not (Test-FolderTrusted $LauncherDir))) {
    Write-Warning "$LauncherDir is owned by another user, is a link, or can be written by other users: launcher skipped (restrict its permissions to enable it)"; return
  }
  $gui = Join-Path $BinDirPath 'mothdex-gui.exe'
  $text = "@echo off`r`n$Marker`r`nsetlocal DisableDelayedExpansion`r`n`"$gui`"`r`nexit /b %errorlevel%`r`n"
  $tmp = Join-Path $LauncherDir ".$LauncherName.$PID.tmp"
  [IO.File]::WriteAllText($tmp, $text, (New-Object Text.UTF8Encoding($false)))
  Move-Item -LiteralPath $tmp -Destination $target -Force
  $State.LauncherWritten = $true
  Write-Output "Launcher: $target (opt out with -NoLauncher; -Uninstall removes it)"
}

# D32 (PRT-G8): without the GUI a launcher of ours would start nothing, so it is removed; never a file without one of our
# markers (Test-HasMarker refuses a reparse point too).
function Remove-Launcher([string]$LauncherDir, [string]$Why, [bool]$Dry) {
  if (-not $LauncherDir) { return }
  $target = Join-Path $LauncherDir $LauncherName
  if (-not (Test-Path -LiteralPath $target)) { return }
  if (-not (Test-HasMarker $target)) { return }
  if ($Dry) { Write-Output "Would remove $target ($Why)"; return }
  Remove-Item -LiteralPath $target -Force
  $State.LauncherRemoved = $true
  Write-Output "Removed $target ($Why)"
}

# T-70 IC-11 (TH-22): ask RetroBat to reload its game list. Literal loopback URL, no proxy, no redirect, 3 seconds,
# never fatal.
function Invoke-FrontendRefresh {
  $request = @{ Uri = $RefreshUrl; UseBasicParsing = $true; MaximumRedirection = 0; TimeoutSec = 3 }
  $savedProxy = $null
  $proxyChanged = $false
  if ((Get-Command Invoke-WebRequest).Parameters.ContainsKey('NoProxy')) {
    $request['NoProxy'] = $true
  } else {
    $savedProxy = [Net.WebRequest]::DefaultWebProxy
    [Net.WebRequest]::DefaultWebProxy = $null
    $proxyChanged = $true
  }
  try {
    [void](Invoke-WebRequest @request)
    Write-Output 'Asked RetroBat to reload its game list.'
  } catch {
    Write-Output 'note: could not ask RetroBat to reload its game list; the Port shows after RetroBat reloads or restarts.'
  } finally {
    if ($proxyChanged) { [Net.WebRequest]::DefaultWebProxy = $savedProxy }
  }
}

# --- install state (docs/contracts/cli/install-state.md) and PATH (T-110 TM-7, TM-8, TM-10, TM-11, TM-14) ---------

# A user PATH entry as a folder, for comparison only.
function ConvertTo-PathKey([string]$Entry) {
  return [Environment]::ExpandEnvironmentVariables($Entry).Trim().Trim('"').TrimEnd('\')
}

function Test-PathListHas([string]$List, [string]$Dir) {
  foreach ($entry in ($List -split ';')) { if ($entry -and ((ConvertTo-PathKey $entry) -ieq $Dir.TrimEnd('\'))) { return $true } }
  return $false
}

# The raw user PATH from the registry: nothing expanded, and its value kind. [Environment]::GetEnvironmentVariable
# would expand %VAR% entries, and writing that back would freeze them (TM-8).
function Get-UserPath {
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
  if (-not $key) { throw 'the user environment key cannot be opened' }
  try {
    $value = $key.GetValue('Path', $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
    if ($null -ne $value) {
      $kind = $key.GetValueKind('Path')
      if (($kind -ne [Microsoft.Win32.RegistryValueKind]::String) -and ($kind -ne [Microsoft.Win32.RegistryValueKind]::ExpandString)) {
        throw "the user PATH has an unexpected registry type ($kind)"
      }
    }
    return [pscustomobject]@{ Value = [string]$value; Kind = $kind }
  } finally { $key.Dispose() }
}

function Set-UserPath([string]$Value, $Kind) {
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
  if (-not $key) { throw 'the user environment key cannot be written' }
  try {
    if ($Value) { $key.SetValue('Path', $Value, $Kind) } else { $key.DeleteValue('Path', $false) }
  } finally { $key.Dispose() }
  # deleting a variable that does not exist changes nothing, and tells running programs to reload (WM_SETTINGCHANGE)
  try { [Environment]::SetEnvironmentVariable('MOTHDEX_PATH_CHANGED', $null, 'User') }
  catch { Write-Warning 'other programs were not told about the new PATH; sign out and in if a new terminal does not see it' }
}

# Appends the folder once and returns 'added', or 'present' when the user PATH already names it. Never the machine PATH.
function Add-UserPathEntry([string]$Dir) {
  $current = Get-UserPath
  if (Test-PathListHas $current.Value $Dir) { return 'present' }
  if ($Dir.IndexOfAny([char[]]';%') -ge 0) { throw "the folder name holds ';' or '%'" }
  $new = $Dir
  # the separator is added even after a trailing one, so that removing our entry restores the value exactly
  if ($current.Value) { $new = "$($current.Value);$Dir" }
  if ($new.Length -gt $MaxPathLength) { throw "the user PATH would be longer than $MaxPathLength characters" }
  Set-UserPath $new $current.Kind
  return 'added'
}

# Removes the last entry that is exactly the recorded text, once; every other byte stays.
function Remove-UserPathEntry([string]$Entry) {
  $current = Get-UserPath
  $parts = New-Object System.Collections.ArrayList
  [void]$parts.AddRange(@($current.Value -split ';'))
  for ($i = $parts.Count - 1; $i -ge 0; $i--) {
    if ($parts[$i] -ceq $Entry) {
      $parts.RemoveAt($i)
      Set-UserPath ($parts -join ';') $current.Kind
      return $true
    }
  }
  return $false
}

function Add-SessionPath([string]$Dir) {
  if (-not (Test-PathListHas $env:Path $Dir)) { $env:Path = "$($env:Path);$Dir" }
}

function Remove-SessionPath([string]$Dir) {
  $env:Path = (@($env:Path -split ';') | Where-Object { $_ -cne $Dir }) -join ';'
}

# True when CMD started this PowerShell to run a command (install.cmd, powershell -File): the copy-paste block is then
# the CMD one, and the PATH change cannot reach that window.
function Test-FromCmd {
  try {
    if (@([Environment]::GetCommandLineArgs() | Where-Object { $_ -match '^[-/](c|command|f|file)$' }).Count -eq 0) { return $false }
    $parent = (Get-CimInstance Win32_Process -Filter "ProcessId = $PID").ParentProcessId
    return (Get-Process -Id $parent).ProcessName -ieq 'cmd'
  } catch { return $false }
}

function Test-Elevated {
  $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
  return (New-Object Security.Principal.WindowsPrincipal($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

# The command the user can copy (never setx). It is printed only for a folder name that cannot break out of its quotes.
function Show-PathBlock([string]$Dir) {
  Write-Output ''
  if ($Dir -notmatch '^[A-Za-z]:\\[\p{L}\p{M}\p{N} _\\.()+''-]*\z') {
    Write-Output "To add mothdex to your PATH, add this folder in 'Edit environment variables for your account': $Dir"
    return
  }
  Write-Output 'To add mothdex to your PATH, copy and run:'
  Write-Output ''
  if ($State.FromCmd) {
    Write-Output ('  powershell -NoProfile -Command "[Environment]::SetEnvironmentVariable(''Path'', [Environment]::GetEnvironmentVariable(''Path'',''User'') + '';{0}'', ''User'')"' -f ($Dir -replace "'", "''"))
  } else {
    Write-Output ('  [Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path","User") + ";{0}", "User")' -f $Dir)
  }
  Write-Output ''
}

# Sets $State.PathResult (added, present or manual) and $State.PathAdded (the entry is ours).
function Update-UserPath([string]$Dir, $Previous) {
  $State.PathAdded = ($null -ne $Previous) -and $Previous.Added
  $State.PathResult = 'manual'
  if ($NoModifyPath) { Show-PathBlock $Dir; return }
  try {
    if ((Test-ReparsePoint $Dir) -or (-not (Test-FolderTrusted $Dir))) {
      Write-Warning "$Dir is a link, is owned by another user or can be written by other users: it is not added to PATH automatically"
      Show-PathBlock $Dir
      return
    }
    if (Test-Elevated) { Write-Warning 'running as administrator: only the PATH of this user account is changed' }
    $result = Add-UserPathEntry $Dir
    if ($result -eq 'added') { $State.PathAdded = $true }
    Add-SessionPath $Dir
    $State.PathResult = $result
  } catch {
    Write-Warning "could not change your user PATH: $($_.Exception.Message)"
    Show-PathBlock $Dir
  }
}

# --- the shortcut (T-110 TM-12, TM-13) ------------------------------------------------------------------------------

# Not a name of ours or a Windows device name.
function Test-AliasName([string]$Name) {
  return ($Name -cmatch '^[a-z][a-z0-9-]{1,15}\z') -and ($Name -cnotmatch '^(mothdex|mothdex-gui|con|prn|aux|nul|com[0-9]|lpt[0-9])\z')
}

# kernel32 for hard links and file identity: neither has a cmdlet that works the same on PowerShell 5.1 and 7.
function Initialize-LinkApi {
  if ('Mothdex.Link' -as [type]) { return }
  Add-Type -Namespace Mothdex -Name Link -MemberDefinition @'
[StructLayout(LayoutKind.Sequential)]
public struct Info {
  public uint Attributes;
  public System.Runtime.InteropServices.ComTypes.FILETIME Created, Accessed, Written;
  public uint Volume, SizeHigh, SizeLow, Links, IndexHigh, IndexLow;
}
[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool GetFileInformationByHandle(Microsoft.Win32.SafeHandles.SafeFileHandle file, out Info info);
[DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
public static extern bool CreateHardLinkW(string newName, string existingName, IntPtr securityAttributes);
'@
}

function Get-FileId([string]$Path) {
  Initialize-LinkApi
  $stream = [IO.File]::Open($Path, [IO.FileMode]::Open, [IO.FileAccess]::Read, [IO.FileShare]'ReadWrite, Delete')
  try {
    $info = New-Object 'Mothdex.Link+Info'
    if (-not [Mothdex.Link]::GetFileInformationByHandle($stream.SafeFileHandle, [ref]$info)) { throw "cannot identify $Path" }
    return "$($info.Volume):$($info.IndexHigh):$($info.IndexLow)"
  } finally { $stream.Dispose() }
}

# True only when both are regular files and one and the same file; any doubt is false.
function Test-SameFile([string]$First, [string]$Second) {
  try {
    if ((Test-ReparsePoint $First) -or (Test-ReparsePoint $Second)) { return $false }
    if (-not ((Test-Path -LiteralPath $First -PathType Leaf) -and (Test-Path -LiteralPath $Second -PathType Leaf))) { return $false }
    return (Get-FileId $First) -ceq (Get-FileId $Second)
  } catch {
    Write-Verbose $_.Exception.Message
    return $false
  }
}

# The recorded shortcut is ours when it is the same file as mothdex.exe, or still the very file that was recorded: a link
# that an interrupted upgrade, a failed rollback or a manual copy of mothdex.exe left naming an older binary.
function Test-OwnAlias([string]$BinDirPath, $Recorded) {
  if (-not ($Recorded -and $Recorded.Alias)) { return $false }
  $link = Join-Path $BinDirPath "$($Recorded.Alias).exe"
  if ((Test-ReparsePoint $link) -or (-not (Test-Path -LiteralPath $link -PathType Leaf))) { return $false }
  if (Test-SameFile $link (Join-Path $BinDirPath 'mothdex.exe')) { return $true }
  if (-not $Recorded.AliasFileId) { return $false }
  try { return (Get-FileId $link) -ceq $Recorded.AliasFileId }
  catch {
    Write-Verbose $_.Exception.Message
    return $false
  }
}

# Removes the renamed-aside links this installer made (<name>.exe.old and <name>.exe.old-<number>), nothing else. One that
# is still running stays.
function Remove-OldAliasFiles([string]$BinDirPath, [string]$Name) {
  $pattern = '^' + [regex]::Escape("$Name.exe") + '\.old(-[0-9]+)?\z'
  Get-ChildItem -LiteralPath $BinDirPath -File -Force -ErrorAction SilentlyContinue |
    Where-Object { ($_.Name -cmatch $pattern) -and (($_.Attributes -band [IO.FileAttributes]::ReparsePoint) -eq 0) } |
    ForEach-Object { Remove-Item -LiteralPath $_.FullName -Force -ErrorAction SilentlyContinue }
}

# Points our shortcut at the mothdex.exe now in place and records the new link's file ID in the existing state (nothing
# else in it changes), so that even an install that fails afterwards leaves no shortcut on the old binary.
function Repair-OwnAlias([string]$BinDirPath, [string]$Name, [bool]$Recorded) {
  try {
    New-AliasLink $BinDirPath $Name
    if (-not $Recorded) { return }
    $file = Join-Path $BinDirPath $StateName
    $id = Get-FileId (Join-Path $BinDirPath "$Name.exe")
    $text = [IO.File]::ReadAllText($file)
    if ($text -match '"alias_file_id"') { $text = $text -replace '"alias_file_id": "[0-9:]*"', "`"alias_file_id`": `"$id`"" }
    else { $text = $text -replace '("alias_kind": "hardlink",)(\r?\n)', "`$1`$2  `"alias_file_id`": `"$id`",`$2" }
    $null = Write-StateText $BinDirPath $text
  } catch { Write-Warning "the shortcut $Name could not be updated: $($_.Exception.Message)" }
}

# The shortcuts that are provably ours without a valid state, in order: the chosen name and the defaults that are the very
# file mothdex.exe is, which only holds before mothdex.exe is replaced or removed (install-state.md section 4).
function Find-UnrecordedAlias([string]$BinDirPath) {
  $names = @(@($Alias) + $AliasDefaults | Where-Object { $_ } | Select-Object -Unique)
  $target = Join-Path $BinDirPath 'mothdex.exe'
  foreach ($name in $names) {
    if ((Test-AliasName $name) -and (Test-SameFile (Join-Path $BinDirPath "$name.exe") $target)) { $name }
  }
}

# What holds the name, or '' when it is free. $Owned is the recorded shortcut that was proven to be ours.
function Find-AliasHolder([string]$BinDirPath, [string]$Name, [string]$Owned) {
  $mine = Join-Path $BinDirPath "$Name.exe"
  foreach ($extension in '.com', '.exe', '.bat', '.cmd', '.ps1') {
    $file = Join-Path $BinDirPath "$Name$extension"
    if (((Test-Path -LiteralPath $file) -or (Test-ReparsePoint $file)) -and -not (($Name -ceq $Owned) -and ($file -ieq $mine))) { return $file }
  }
  # cmdlets, functions, aliases and programs on PATH, as far as this process sees them
  foreach ($command in @(Get-Command -Name $Name -All -ErrorAction SilentlyContinue)) {
    if (($Name -ceq $Owned) -and ($command.CommandType -eq 'Application') -and ($command.Source -ieq $mine)) { continue }
    if (($command.CommandType -eq 'Application') -and $command.Source) { return $command.Source }
    return "the $($command.CommandType) $($command.Name)"
  }
  return ''
}

# A name the user chose has no fallback, and when it is taken a shortcut of ours stays; otherwise the recorded one, then
# mdex, then mthd. '' means none.
function Select-Alias([string]$BinDirPath, [string]$Owned) {
  if ($NoAlias) { return '' }
  if ($Alias) { $names = @($Alias) } else { $names = @(@($Owned) + $AliasDefaults | Where-Object { $_ } | Select-Object -Unique) }
  foreach ($name in $names) {
    $holder = Find-AliasHolder $BinDirPath $name $Owned
    if (-not $holder) { return $name }
    Write-Warning "$name is already used ($holder): left alone"
  }
  if ($Alias -and $Owned) {
    Write-Warning "keeping the shortcut $Owned"
    return $Owned
  }
  return ''
}

# Creates or recreates <Name>.exe as a hard link to mothdex.exe (an upgrade replaces mothdex.exe, so an older link still
# names the old file). An old link that is running can be renamed but not deleted: it goes at the next install.
function New-AliasLink([string]$BinDirPath, [string]$Name) {
  $target = Join-Path $BinDirPath 'mothdex.exe'
  $link = Join-Path $BinDirPath "$Name.exe"
  if (Test-SameFile $link $target) { return }
  $old = ''
  if (Test-Path -LiteralPath $link) {
    $old = "$link.old"
    if (Test-Path -LiteralPath $old) { Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue }
    if (Test-Path -LiteralPath $old) { $old = "$link.old-$PID" }
    Move-Item -LiteralPath $link -Destination $old
  }
  try {
    Initialize-LinkApi
    if (-not [Mothdex.Link]::CreateHardLinkW($link, $target, [IntPtr]::Zero)) {
      throw "Windows error $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
    }
    if (-not (Test-SameFile $link $target)) { throw 'the link does not name mothdex.exe' }
  } catch {
    if ($old -and -not (Test-Path -LiteralPath $link)) { Move-Item -LiteralPath $old -Destination $link }
    throw
  }
  if ($old) { Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue }
}

# Removes a shortcut proven to be ours; one that is running is renamed aside.
function Remove-AliasLink([string]$BinDirPath, [string]$Name) {
  $link = Join-Path $BinDirPath "$Name.exe"
  try {
    try { Remove-Item -LiteralPath $link -Force } catch { Move-Item -LiteralPath $link -Destination "$link.old-$PID" }
    Write-Output "Removed $link"
  } catch { Write-Warning "could not remove ${link}: $($_.Exception.Message)" }
}

# Sets $State.Alias, and $State.AliasNew to the shortcut this run creates. $Owned is the recorded or adopted shortcut that was
# our hard link before mothdex.exe was replaced; it stays until the new state is written.
function Update-Alias([string]$BinDirPath, [string]$Owned) {
  $name = Select-Alias $BinDirPath $Owned
  if ($name) {
    try {
      New-AliasLink $BinDirPath $name
      if ($name -cne $Owned) { $State.AliasNew = $name }
    }
    catch {
      Write-Warning "cannot create the shortcut $name (the file system may not support hard links): $($_.Exception.Message)"
      if ($Owned -and ($Owned -cne $name)) { $name = $Owned } else { $name = '' }
    }
  }
  $State.Alias = $name
}

# After the new state is written: the shortcut it replaces goes.
function Remove-ReplacedAlias([string]$BinDirPath, [string]$Owned) {
  if ($Owned -and ($Owned -cne $State.Alias) -and (Test-Path -LiteralPath (Join-Path $BinDirPath "$Owned.exe"))) { Remove-AliasLink $BinDirPath $Owned }
}

# After the new state is written without a valid one before it: every other default shortcut of ours goes. $Found maps a
# name to the file ID its link had while it was mothdex.exe; a file that has another one now stays.
function Remove-UnrecordedAlias([string]$BinDirPath, [hashtable]$Found, [string]$Owned) {
  foreach ($name in @($Found.Keys)) {
    if (($name -ceq $State.Alias) -or ($name -ceq $Owned)) { continue }
    $link = Join-Path $BinDirPath "$name.exe"
    try {
      if ((-not (Test-ReparsePoint $link)) -and (Test-Path -LiteralPath $link -PathType Leaf) -and ((Get-FileId $link) -ceq $Found[$name])) {
        Write-Warning "removing the shortcut ${name}: no install state recorded it"
        Remove-AliasLink $BinDirPath $name
      }
    } catch { Write-Warning "could not check ${link}: $($_.Exception.Message)" }
  }
}

# The state could not be written: no shortcut that nothing records is left behind. An earlier one stays.
function Undo-NewAlias([string]$BinDirPath, [string]$Owned) {
  $name = $State.AliasNew
  if (-not $name) { return }
  if (Test-SameFile (Join-Path $BinDirPath "$name.exe") (Join-Path $BinDirPath 'mothdex.exe')) {
    Remove-AliasLink $BinDirPath $name
    Write-Warning "the shortcut $name was removed because it could not be recorded"
  }
  $State.Alias = $Owned
}

# Every value is checked again on read (TM-14). An invalid file counts as absent: warned about, nothing it names touched.
function Read-InstallState([string]$BinDirPath) {
  $file = Join-Path $BinDirPath $StateName
  if (-not (Test-Path -LiteralPath $file) -and -not (Test-ReparsePoint $file)) { return $null }
  try {
    if (Test-ReparsePoint $file) { throw 'a link' }
    $item = Get-Item -LiteralPath $file -Force
    if ($item.PSIsContainer -or ($item.Length -gt $StateMaxBytes)) { throw 'not a small regular file' }
    $text = [IO.File]::ReadAllText($file)
    $data = $text | ConvertFrom-Json
    foreach ($name in 'schema_version', 'source', 'dir', 'version', 'alias', 'alias_kind', 'path_added', 'path_kind', 'path_file', 'path_value', 'installed_at') {
      if (-not $data.PSObject.Properties[$name]) { throw "no $name" }
    }
    if (($data.schema_version -is [string]) -or ($data.schema_version -ne 1)) { throw 'schema' }
    if (($data.source -cne 'installer') -or ([string]$data.dir -ine $BinDirPath) -or (-not (Test-Version ([string]$data.version)))) { throw 'source, dir or version' }
    $alias = [string]$data.alias
    # absent in a state written before the field existed
    $aliasFileId = ''
    if ($data.PSObject.Properties['alias_file_id']) { $aliasFileId = [string]$data.alias_file_id }
    if ($aliasFileId -and ((-not $alias) -or ($aliasFileId -cnotmatch '^[0-9]{1,10}:[0-9]{1,10}:[0-9]{1,10}\z'))) { throw 'alias_file_id' }
    if ($alias) {
      if ((-not (Test-AliasName $alias)) -or ($data.alias_kind -cne 'hardlink')) { throw 'alias' }
    } elseif ([string]$data.alias_kind -cne '') { throw 'alias_kind' }
    if (($data.path_added -isnot [bool]) -or ([string]$data.path_file -cne '')) { throw 'path_added or path_file' }
    if ($data.path_added) {
      if (($data.path_kind -cne 'user_env') -or ([string]$data.path_value -ine $BinDirPath)) { throw 'path_value' }
    } elseif (([string]$data.path_kind -cne '') -or ([string]$data.path_value -cne '')) { throw 'path_kind' }
    # read from the text: PowerShell 7 turns a date string into a DateTime
    if ($text -notmatch '"installed_at"\s*:\s*"([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+(Z|[+-][0-9:]+))"') { throw 'installed_at' }
    return [pscustomobject]@{ Added = [bool]$data.path_added; Value = [string]$data.path_value; InstalledAt = $Matches[1]; Alias = $alias; AliasFileId = $aliasFileId }
  } catch {
    Write-Warning "ignoring ${file}: it is not a valid install state of this folder"
    return $null
  }
}

function ConvertTo-JsonString([string]$Value) { return '"' + $Value.Replace('\', '\\').Replace('"', '\"') + '"' }

# Canonical layout, no byte order mark, atomic (temporary file in the same folder, then rename), never through a link.
# Write-InstallState and Write-StateText return $false, after a warning, when nothing was written.
function Write-InstallState([string]$BinDirPath, $Fields) {
  $file = Join-Path $BinDirPath $StateName
  $unavailable = 'mothdex upgrade will not be available for this install'
  if ((Test-ReparsePoint $file) -or (Test-Path -LiteralPath $file -PathType Container)) {
    Write-Warning "$file is not a regular file: left alone; $unavailable"
    return $false
  }
  $lines = @()
  foreach ($key in $Fields.Keys) {
    $value = $Fields[$key]
    if ($value -is [bool]) { $text = $value.ToString().ToLowerInvariant() }
    elseif ($value -is [int]) { $text = [string]$value }
    else { $text = ConvertTo-JsonString $value }
    $lines += "  `"$key`": $text"
  }
  return Write-StateText $BinDirPath ("{`n" + ($lines -join ",`n") + "`n}`n")
}

function Write-StateText([string]$BinDirPath, [string]$Json) {
  $file = Join-Path $BinDirPath $StateName
  $unavailable = 'mothdex upgrade will not be available for this install'
  if ((Test-ReparsePoint $file) -or (Test-Path -LiteralPath $file -PathType Container)) {
    Write-Warning "$file is not a regular file: left alone; $unavailable"
    return $false
  }
  $tmp = Join-Path $BinDirPath "$StateName.new.$PID"
  try {
    $bytes = (New-Object Text.UTF8Encoding($false)).GetBytes($Json)
    $stream = [IO.File]::Open($tmp, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write)
    try { $stream.Write($bytes, 0, $bytes.Length) } finally { $stream.Dispose() }
    Move-Item -LiteralPath $tmp -Destination $file -Force
    return $true
  } catch {
    Write-Warning "cannot write ${file}: $unavailable"
    return $false
  } finally {
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue }
  }
}

# The closing message, in Portuguese when Windows speaks Portuguese, else English.
function Show-FinalMessage([string]$Dir, [string]$Installed) {
  $ok = [char]0x2713
  $a = [char]0x00E1   # a acute
  $t = [char]0x00E3   # a tilde
  $o = [char]0x00F4   # o circumflex
  $command = 'mothdex'
  if ($State.Alias) { $command = $State.Alias }
  Write-Output ''
  if ((Get-UICulture).Name -like 'pt*') {
    Write-Output "mothdex $Installed instalado em $Dir"
    if ($State.PathResult -eq 'manual') { Write-Output "O PATH n${t}o foi alterado. Use o comando acima." }
    elseif ($State.FromCmd) { Write-Output "$ok PATH do usu${a}rio atualizado. Abra um terminal novo." }
    elseif ($State.PathResult -eq 'present') { Write-Output "$ok A pasta j${a} est${a} no PATH do usu${a}rio. Nesta janela j${a} funciona." }
    else { Write-Output "$ok PATH do usu${a}rio atualizado. Nesta janela j${a} funciona; em outras, abra um terminal novo." }
    if ($State.Alias) { Write-Output "Atalho: $($State.Alias)" }
    elseif (-not $NoAlias) { Write-Output "Sem atalho: os nomes j${a} est${a}o em uso ou o link n${t}o p${o}de ser criado (veja acima)." }
    Write-Output "Teste: $command --version"
  } else {
    Write-Output "mothdex $Installed installed in $Dir"
    if ($State.PathResult -eq 'manual') { Write-Output 'PATH was not changed. Use the command above.' }
    elseif ($State.FromCmd) { Write-Output "$ok User PATH updated. Open a new terminal." }
    elseif ($State.PathResult -eq 'present') { Write-Output "$ok The folder is already on your user PATH. It works in this window." }
    else { Write-Output "$ok User PATH updated. It works in this window; in others, open a new terminal." }
    if ($State.Alias) { Write-Output "Shortcut: $($State.Alias)" }
    elseif (-not $NoAlias) { Write-Output 'No shortcut: the names are taken or the link could not be created (see above).' }
    Write-Output "Test: $command --version"
  }
}

# --- main ----------------------------------------------------------------------------------------------------------

try {
& {
$State.FromCmd = Test-FromCmd
if ($Alias -and -not (Test-AliasName $Alias)) { Fail 'invalid -Alias: use 2 to 16 characters, a-z 0-9 and -, starting with a letter (not mothdex)' }
$arch = Get-TargetArch
$retrobat = Find-RetroBat
if (-not $BinDir) { $BinDir = Join-Path $env:LOCALAPPDATA 'Programs\mothdex' }
$BinDir = Resolve-BinDir $BinDir
$binInLocalAppData = Test-UnderPath $BinDir ([IO.Path]::GetFullPath($env:LOCALAPPDATA))
if (Test-ReparsePoint $BinDir) { Fail "refusing BinDir '$BinDir': it is a junction or symbolic link" }
if ((-not $binInLocalAppData) -and (Test-Path -LiteralPath $BinDir) -and (-not (Test-FolderTrusted $BinDir))) {
  Fail "refusing BinDir '$BinDir': it exists, and its owner is not you or an administrator, or another user can write to it"
}
$exe = Join-Path $BinDir 'mothdex.exe'
$guiExe = Join-Path $BinDir 'mothdex-gui.exe'
$launcherDir = ''
if ($retrobat) { $launcherDir = Join-Path $retrobat 'roms\windows' }
$profileId = 'generic'
if ($retrobat) { $profileId = 'retrobat' }
Write-Output "System: windows_$arch, profile: $profileId"

if ($Uninstall) {
  $previous = Read-InstallState $BinDir
  if ($previous -and $previous.Alias) {
    $link = Join-Path $BinDir "$($previous.Alias).exe"
    if (Test-OwnAlias $BinDir $previous) {
      if ($DryRun) { Write-Output "Would remove $link" } else {
        Remove-AliasLink $BinDir $previous.Alias
        Remove-OldAliasFiles $BinDir $previous.Alias
      }
    } elseif (Test-Path -LiteralPath $link) {
      Write-Warning "keeping ${link}: it is not the shortcut this installer created"
    }
  }
  # without a valid state only a shortcut proven ours is removed, checked before mothdex.exe goes; never a PATH entry
  if (-not $previous) {
    foreach ($name in @(Find-UnrecordedAlias $BinDir)) {
      if ($DryRun) { Write-Output "Would remove $(Join-Path $BinDir "$name.exe")" } else { Remove-AliasLink $BinDir $name }
    }
  }
  if (Test-Path -LiteralPath $exe) {
    if ($DryRun) { Write-Output "Would remove $exe" } else { Remove-Item -LiteralPath $exe -Force; Write-Output "Removed $exe" }
  } else { Write-Output "No binary at $exe" }
  if (Test-Path -LiteralPath $guiExe) {
    if ($DryRun) { Write-Output "Would remove $guiExe" } else { Remove-Item -LiteralPath $guiExe -Force; Write-Output "Removed $guiExe" }
    # SDL2.dll is ours only next to our mothdex-gui.exe
    $dll = Join-Path $BinDir 'SDL2.dll'
    if (Test-Path -LiteralPath $dll) {
      if ($DryRun) { Write-Output "Would remove $dll" } else { Remove-Item -LiteralPath $dll -Force; Write-Output "Removed $dll" }
    }
  }
  $licenses = Join-Path $BinDir $LicensesName
  if ((Test-Path -LiteralPath $licenses) -or (Test-ReparsePoint $licenses)) {
    if ($DryRun) { Write-Output "Would remove $licenses" } else {
      Remove-Licenses $licenses $false
      if (-not (Test-Path -LiteralPath $licenses)) { Write-Output "Removed $licenses" }
    }
  }
  # the lock file of mothdex upgrade: ours when it is a regular file, not a link
  $lock = Join-Path $BinDir $LockName
  if ((Test-Path -LiteralPath $lock) -or (Test-ReparsePoint $lock)) {
    if ((Test-ReparsePoint $lock) -or (-not (Test-Path -LiteralPath $lock -PathType Leaf))) { Write-Warning "keeping ${lock}: it is not a regular file" }
    elseif ($DryRun) { Write-Output "Would remove $lock" }
    else {
      try { Remove-Item -LiteralPath $lock -Force; Write-Output "Removed $lock" }
      catch { Write-Warning "could not remove ${lock}: $($_.Exception.Message)" }
    }
  }
  if ($launcherDir) {
    $launcherFile = Join-Path $launcherDir $LauncherName
    if (Test-Path -LiteralPath $launcherFile) {
      if (Test-HasMarker $launcherFile) {
        if ($DryRun) { Write-Output "Would remove $launcherFile" } else { Remove-Item -LiteralPath $launcherFile -Force; Write-Output "Removed $launcherFile" }
      } else { Write-Warning "keeping $launcherFile`: it was not created by this installer" }
    }
  }
  if ($previous) {
    $stateFile = Join-Path $BinDir $StateName
    if ($NoModifyPath) {
      if ($previous.Added) { Write-Output "Keeping $BinDir in your user PATH (-NoModifyPath)" }
    } elseif ($DryRun) {
      if ($previous.Added) { Write-Output "Would remove $BinDir from your user PATH" }
      Write-Output "Would remove $stateFile"
    } else {
      $keepState = $false
      if ($previous.Added) {
        try {
          if (Remove-UserPathEntry $previous.Value) { Write-Output "Removed $($previous.Value) from your user PATH" }
          Remove-SessionPath $previous.Value
        } catch {
          $keepState = $true
          Write-Warning "could not change your user PATH: $($_.Exception.Message). Remove this entry yourself: $($previous.Value)"
        }
      }
      if (-not $keepState) { Remove-Item -LiteralPath $stateFile -Force; Write-Output "Removed $stateFile" }
    }
  } else {
    Write-Output "note: no install state in ${BinDir}: PATH entries are not removed without it; remove any for this folder by hand."
  }
  Write-Output 'Your configuration, data, history, cache and ROMs were not touched.'
  return
}

$work = Join-Path ([IO.Path]::GetTempPath()) ("mothdex-install-" + [Guid]::NewGuid().ToString('N'))
$new = ''
New-Item -ItemType Directory -Path $work | Out-Null
try {
  if (-not $Version) {
    Get-Remote "$Base/latest/download/checksums.txt" (Join-Path $work 'latest.txt')
    $names = @(Get-Content -LiteralPath (Join-Path $work 'latest.txt') | ForEach-Object {
        if ($_ -match "^[0-9a-fA-F]{64}\s+\*?mothdex_(.+)_windows_$arch\.zip\s*$") { $Matches[1] } })
    if ($names.Count -ne 1) { Fail "the latest release has no single archive for windows_$arch" }
    $Version = $names[0]
  }
  $Version = $Version -replace '^v', ''
  if (-not (Test-Version $Version)) { Fail "invalid version '$Version' (expected X.Y.Z or X.Y.Z-rc.1)" }
  $tag = "v$Version"
  $url = "$Base/download/$tag"
  $zipName = "mothdex_${Version}_windows_$arch.zip"
  $zip = Join-Path $work $zipName
  $checksums = Join-Path $work 'checksums.txt'

  Write-Output "Downloading $zipName from $url"
  Get-Remote "$url/checksums.txt" $checksums
  Get-Remote "$url/$zipName" $zip

  $signature = Test-Signature $url $tag $work $zip
  Assert-ArchiveHash $zip $checksums $zipName

  $staged = Join-Path $work 'mothdex.exe'
  Expand-Binary $zip $staged

  # T-70 IC-3: whether a GUI archive exists comes only from the verified checksums.txt. Not listed: skip with a note.
  # Listed but not downloadable, or failing verification: abort the whole install, before anything is written.
  $guiZipName = "mothdex-gui_${Version}_windows_$arch.zip"
  $guiReady = $false
  $guiNotices = @()
  $guiStage = Join-Path $work 'gui'
  $listedCount = Get-ListedCount $checksums $guiZipName
  if ($listedCount -gt 1) { Fail "checksums.txt lists $guiZipName more than once" }
  if ($listedCount -eq 1) {
    if (-not $NoGui) {
      $guiZip = Join-Path $work $guiZipName
      try { Get-Remote "$url/$guiZipName" $guiZip } catch { Fail "$guiZipName is listed in checksums.txt but could not be downloaded: nothing was installed" }
      Assert-ArchiveHash $guiZip $checksums $guiZipName
      if ($signature -eq 'GitHub attestation verified') {
        $r = Invoke-Native 'gh' @('attestation', 'verify', $guiZip, '--repo', $Repo, '--signer-workflow', "$Repo/.github/workflows/release.yml", '--source-ref', "refs/tags/$tag")
        if ($r.Code -ne 0) { Fail "gh attestation verification failed for ${guiZipName}: $($r.Output)" }
      }
      New-Item -ItemType Directory -Path $guiStage | Out-Null
      $guiNotices = @(Expand-GuiArchive $guiZip $guiZipName $guiStage)
      $guiReady = $true
    }
  } elseif (-not $NoGui) {
    Write-Output "note: release $tag has no GUI archive for windows_${arch}: CLI only"
  }

  if ($DryRun) {
    Write-Output "Dry run: nothing was installed. Verified $zipName ($signature)."
    Write-Output "Would install: $exe"
    $dryGui = 'none' # eligible, none (the GUI would not be installed) or unknown (eligibility not checked)
    if ($guiReady) {
      Write-Output "GUI archive: $guiZipName (verified)"
      if (Test-Path -LiteralPath $BinDir) {
        $result = Install-Gui $guiStage $BinDir $false
        if ($result.Verdict -eq 'eligible') { $dryGui = 'eligible'; Write-Output "GUI eligibility: eligible ($($result.Message)); would install $guiExe, SDL2.dll and $(Join-Path $BinDir $LicensesName)" }
        elseif ($result.Verdict -eq 'not-eligible') { Write-Output "GUI eligibility: not eligible: $($result.Message); the GUI would not be installed"; Remove-GuiFiles $BinDir 'not eligible' $true }
        else { Write-Output "GUI eligibility: the probe failed (exit $($result.Code)): $($result.Message)"; Remove-GuiFiles $BinDir 'probe error' $true }
      } else { $dryGui = 'unknown'; Write-Output "GUI eligibility: not checked ($BinDir does not exist yet)" }
    } else {
      $why = 'this release has no GUI archive'
      if ($NoGui) { $why = '-NoGui' }
      Remove-GuiFiles $BinDir $why $true
    }
    if ($dryGui -eq 'eligible') {
      if ((-not $NoLauncher) -and $launcherDir) { Write-Output "Would write: $(Join-Path $launcherDir $LauncherName)" }
    } elseif ($dryGui -eq 'unknown') {
      if ((-not $NoLauncher) -and $launcherDir) { Write-Output 'Launcher: would be written only if the GUI turns out to be eligible' }
    } else {
      Remove-Launcher $launcherDir 'the GUI would not be installed' $true
    }
    $previous = Read-InstallState $BinDir
    $owned = ''
    if (Test-OwnAlias $BinDir $previous) { $owned = $previous.Alias }
    elseif ((-not $previous) -and (-not $NoAlias)) { $owned = [string](@(Find-UnrecordedAlias $BinDir) | Select-Object -First 1) }
    $name = Select-Alias $BinDir $owned
    if ($name -and ($name -ceq $owned)) { Write-Output "Would keep the shortcut $(Join-Path $BinDir "$name.exe")" }
    elseif ($name) { Write-Output "Would create the shortcut $(Join-Path $BinDir "$name.exe")" }
    if (-not $previous) {
      foreach ($other in @(Find-UnrecordedAlias $BinDir)) {
        if (($other -cne $name) -and ($AliasDefaults -ccontains $other)) { Write-Output "Would remove $(Join-Path $BinDir "$other.exe")" }
      }
    }
    return
  }

  if (-not (Test-Path -LiteralPath $BinDir)) {
    New-Item -ItemType Directory -Path $BinDir | Out-Null
    if (-not $binInLocalAppData) { Protect-Folder $BinDir }
  }
  # whether a shortcut is ours (recorded, or adopted without a valid state) is decided before mothdex.exe is replaced
  # (TM-12, TM-13)
  $previous = Read-InstallState $BinDir
  $owned = ''
  $unrecorded = @{}
  if (Test-OwnAlias $BinDir $previous) {
    $owned = $previous.Alias
    Remove-OldAliasFiles $BinDir $owned
  } elseif (-not $previous) {
    $found = @(Find-UnrecordedAlias $BinDir)
    if (($found.Count -gt 0) -and (-not $NoAlias)) { $owned = $found[0] }
    foreach ($name in @($found | Where-Object { $AliasDefaults -ccontains $_ })) { $unrecorded[$name] = Get-FileId (Join-Path $BinDir "$name.exe") }
  }
  $new = Join-Path $BinDir ".mothdex.new.$PID.exe"
  Copy-Item -LiteralPath $staged -Destination $new -Force
  try { Move-Item -LiteralPath $new -Destination $exe -Force }
  finally { if ($owned) { Repair-OwnAlias $BinDir $owned ([bool]$previous) } }
  Write-Output "Installed $exe $Version ($signature)"

  $guiInstalled = $false
  if ($guiReady) {
    $result = Install-Gui $guiStage $BinDir $true
    if ($result.Verdict -eq 'eligible') {
      $guiInstalled = $true
      Write-Output "Installed $guiExe ($($result.Message))"
      Install-Licenses $guiStage $guiNotices $BinDir
    } elseif ($result.Verdict -eq 'not-eligible') {
      Write-Warning "mothdex-gui was not installed: $($result.Message). The CLI works; no launcher is written, because a Port has no terminal for 'mothdex tui'."
    } else {
      # a probe failure of the Windows archive is a packaging bug: reported as an error, the CLI install still completes (IC-9)
      Write-Warning "error: mothdex-gui.exe --probe failed (exit $($result.Code)): $($result.Message)"
      Write-Warning 'error: mothdex-gui.exe and SDL2.dll were not installed; the CLI install is complete.'
      $State.Failed = $true
    }
  }
  if (-not $guiInstalled) {
    $why = 'this release has no GUI archive'
    if ($NoGui) { $why = '-NoGui' } elseif ($guiReady) { $why = 'not installed: see above' }
    Remove-GuiFiles $BinDir $why $false
  }

  # D32 (PRT-G8): the launcher is written only when the GUI is installed (and -NoLauncher was not given); without the GUI an existing
  # launcher of ours is removed, and a user's file is never touched
  if ($guiInstalled) {
    if ((-not $NoLauncher) -and $launcherDir) { Install-Launcher $launcherDir $BinDir }
    elseif ((-not $NoLauncher) -and $Launcher) { Write-Output 'note: RetroBat was not found: launcher skipped' }
  } else {
    if ($Launcher) { Write-Output "note: no launcher: it is written only when the GUI is installed (a Port has no terminal for 'mothdex tui')" }
    Remove-Launcher $launcherDir 'the GUI is not installed: a Port needs it' $false
  }
  if (($State.LauncherWritten -or $State.LauncherRemoved) -and ($profileId -eq 'retrobat')) { Invoke-FrontendRefresh }
  # TM-11: PATH and the install state change only after the binaries are in place and --version passed.
  $check = Invoke-Native $exe @('--version')
  if ($check.Code -ne 0) {
    Write-Warning "$exe --version exited with $($check.Code); the file is installed. PATH was not changed."
  } elseif ($State.Failed) {
    Write-Output $check.Output
    Write-Warning 'a step failed (see above): PATH was not changed'
    Show-PathBlock $BinDir
  } else {
    Write-Output $check.Output
    Update-Alias $BinDir $owned
    Update-UserPath $BinDir $previous
    $now = [DateTime]::UtcNow.ToString("yyyy-MM-dd'T'HH:mm:ss'Z'", [Globalization.CultureInfo]::InvariantCulture)
    $installedAt = $now
    if ($previous) { $installedAt = $previous.InstalledAt }
    $kind = ''
    $value = ''
    if ($State.PathAdded) { $kind = 'user_env'; $value = $BinDir }
    $recordedLauncher = ''
    if ($launcherDir) {
      $candidate = Join-Path $launcherDir $LauncherName
      if ((Test-Path -LiteralPath $candidate) -and (Test-HasMarker $candidate)) { $recordedLauncher = $candidate }
    }
    $aliasKind = ''
    $aliasFileId = ''
    if ($State.Alias) {
      $aliasKind = 'hardlink'
      try { $aliasFileId = Get-FileId (Join-Path $BinDir "$($State.Alias).exe") } catch { Write-Warning "cannot identify the shortcut: $($_.Exception.Message)" }
    }
    $written = Write-InstallState $BinDir ([ordered]@{
        schema_version = 1; source = 'installer'; installer = 'install.ps1'; dir = $BinDir; version = $Version
        target = "windows_$arch"; profile = $profileId; gui = $guiInstalled; alias = $State.Alias; alias_kind = $aliasKind; alias_file_id = $aliasFileId
        path_added = $State.PathAdded; path_kind = $kind; path_file = ''; path_value = $value; launcher = $recordedLauncher
        installed_at = $installedAt; updated_at = $now; updated_by = 'installer'
      })
    if ($written) {
      if ($unrecorded.ContainsKey($owned) -and ($owned -cne $State.Alias)) { Write-Warning "removing the shortcut ${owned}: no install state recorded it" }
      Remove-ReplacedAlias $BinDir $owned
      Remove-UnrecordedAlias $BinDir $unrecorded $owned
    } else { Undo-NewAlias $BinDir $owned }
    Show-FinalMessage $BinDir $Version
  }
} finally {
  if ($new) { Remove-Item -LiteralPath $new -Force -ErrorAction SilentlyContinue }
  Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}
}
# the status is ours: a native command above (the installed binary's --version) must not leak into it. No `exit`: it
# would close the window of a user who evaluated this script (TM-3).
$global:LASTEXITCODE = [int]$State.Failed
} catch {
  $global:LASTEXITCODE = 1
  throw
}
}
