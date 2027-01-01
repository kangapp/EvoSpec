#Requires -Version 5.1
# --base-url is the repository URL. --dest names a new portable executable.
$ErrorActionPreference = 'Stop'
$windowsHost = $env:OS -eq 'Windows_NT'
$base = 'https://github.com/kangapp/EvoSpec'
$tag = ''
$dest = if ($windowsHost) { 'evospec.exe' } else { 'evospec' }
$installCLI = $false
$allowHTTP = $false
for ($i = 0; $i -lt $args.Count; $i++) {
    $flag = $args[$i]
    if ($flag -in '--version', '--dest', '--base-url') {
        $i++
        if ($i -ge $args.Count -or !$args[$i]) { throw "$flag 缺少值" }
        $value = $args[$i]
    }
    switch ($flag) {
        '--version' { $tag = $value }
        '--dest' { $dest = $value }
        '--base-url' { $base = $value }
        '--install-cli' { $installCLI = $true }
        '--allow-insecure-http' { $allowHTTP = $true }
        default { throw "未知参数 $flag" }
    }
}

$ext = ''
if ($windowsHost) {
    $arch = $env:PROCESSOR_ARCHITEW6432
    if (!$arch) { $arch = $env:PROCESSOR_ARCHITECTURE }
    if ($arch -ne 'AMD64') { throw "不支持 Windows $arch" }
    $platform = 'windows-amd64'
    $ext = '.exe'
    $curl = 'curl.exe'
} else {
    if ($IsMacOS) { $os = 'darwin' } elseif ($IsLinux) { $os = 'linux' } else { throw '不支持当前系统' }
    switch ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
        'X64' { $platform = "$os-amd64" }
        'Arm64' { $platform = "$os-arm64" }
        default { throw '不支持当前架构' }
    }
    $curl = 'curl'
}
$protocols = '=https'
if ($base -cmatch '^http://.' -and $allowHTTP) {
    $protocols = '=http,https'
} elseif ($base -cnotmatch '^https://.') {
    throw '仅允许 HTTPS'
}
$base = $base.TrimEnd('/')
if ($tag) {
    if ($tag -cnotmatch '\Av[0-9]+\.[0-9]+\.[0-9]+\z') { throw '版本格式应为 vX.Y.Z' }
    $url = "$base/releases/download/$tag"
} else {
    $url = "$base/releases/latest/download"
}
$dest = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($dest)
if (Test-Path -LiteralPath $dest) { throw "拒绝覆盖 $dest" }
$parent = [IO.Path]::GetDirectoryName($dest)
if (![IO.Directory]::Exists($parent)) { throw '目标目录不存在' }

function Get-ReleaseFile($name, $path) {
    & $curl -q --fail --silent --show-error --globoff --location --max-redirs 5 --proto $protocols --proto-redir $protocols --output $path --url "$url/$name"
    if ($LASTEXITCODE -ne 0) { throw "下载失败 $name" }
}

Write-Host '同源 SHA256SUMS 仅证完整性不证发布者身份。请确认下载来源可信。'
$published = $false
$temp = $null
try {
    if ($windowsHost) {
        $dir = [IO.DirectoryInfo]::new((Join-Path $parent ('.evospec-' + [Guid]::NewGuid())))
        $acl = [Security.AccessControl.DirectorySecurity]::new()
        $acl.SetAccessRuleProtection($true, $false)
        $user = [Security.Principal.WindowsIdentity]::GetCurrent().User
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($user, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'))
        if ($PSVersionTable.PSEdition -eq 'Desktop') {
            $dir.Create($acl)
        } else {
            [IO.FileSystemAclExtensions]::Create($dir, $acl)
        }
        $temp = $dir.FullName
    } else {
        $tmpPath = & mktemp -d (Join-Path $parent '.evospec-XXXXXXXX')
        if ($LASTEXITCODE -ne 0) { throw '无法创建临时目录' }
        $temp = $tmpPath
    }
    $sums = Join-Path $temp 'SHA256SUMS'
    $bin = Join-Path $temp "bin$ext"
    Get-ReleaseFile 'SHA256SUMS' $sums
    $version = if ($tag) { [regex]::Escape($tag.Substring(1)) } else { '[0-9]+\.[0-9]+\.[0-9]+' }
    $suffix = [regex]::Escape($platform + $ext)
    $records = @(Get-Content -LiteralPath $sums | Where-Object { $_ -cmatch "^\S+\s+evospec-$version-$suffix(\s|$)" })
    if ($records.Count -ne 1 -or $records[0] -cnotmatch "^([0-9a-fA-F]{64})\s+(evospec-$version-$suffix)$") {
        throw 'SHA256SUMS 缺少唯一有效的平台文件记录（若未指定版本，请传 --version vX.Y.Z 指向主程序发布页）'
    }
    $expected = $Matches[1]
    Get-ReleaseFile $Matches[2] $bin
    if ((Get-FileHash -LiteralPath $bin -Algorithm SHA256).Hash -ne $expected) { throw 'SHA-256 校验失败，已停止安装' }
    if (!$windowsHost) {
        & chmod 700 $bin
        if ($LASTEXITCODE -ne 0) { throw '无法设置执行权限' }
    }
    [IO.File]::Move($bin, $dest)
    $published = $true
    & $dest --version
    if ($LASTEXITCODE -ne 0) { throw '程序启动失败' }
    if ($installCLI) {
        & $dest install cli --path skip
        if ($LASTEXITCODE -ne 0) { throw 'install cli 失败' }
    }
    $published = $false
    Write-Host "已核验 $dest。下一步可运行 & '$dest' check。启用项目请另行确认。"
} finally {
    if ($published) { [IO.File]::Delete($dest) }
    if ($temp) { Remove-Item -LiteralPath $temp -Recurse -Force }
}
