$ErrorActionPreference = 'Stop'
$root = (Resolve-Path -LiteralPath $PSScriptRoot).Path
$build = Join-Path $root '_manual/build'
if ((git -C $root branch --show-current) -ne 'gh-pages') { throw '需要 gh-pages 工作区' }
if (!(Test-Path -LiteralPath (Join-Path $build 'index.html'))) { throw '请先运行 npm run build' }
# 仅清理上次发布清单内的文件，以便移除失效的页面和带哈希的资源。
$manifest = Join-Path $root '_manual/published-files.txt'
if (Test-Path -LiteralPath $manifest) {
    foreach ($name in Get-Content -LiteralPath $manifest) {
        if (!$name -or $name -match '(^[._]|(^|[/\\])\.\.([/\\]|$)|:)' -and $name -ne '.nojekyll') { throw "非法发布路径 $name" }
        $file = [IO.Path]::GetFullPath((Join-Path $root $name))
        if (!$file.StartsWith($root + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw "路径越界 $file" }
        if (Test-Path -LiteralPath $file -PathType Leaf) { Remove-Item -LiteralPath $file }
    }
}
$published = foreach ($item in Get-ChildItem -LiteralPath $build -File -Recurse -Force) {
    $relative = [IO.Path]::GetRelativePath($build, $item.FullName)
    $target = Join-Path $root $relative
    [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($target)) | Out-Null
    Copy-Item -LiteralPath $item.FullName -Destination $target -Force
    $relative.Replace('\','/')
}
$published | Sort-Object | Set-Content -LiteralPath $manifest
