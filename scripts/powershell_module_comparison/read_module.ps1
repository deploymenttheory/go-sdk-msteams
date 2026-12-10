#Requires -Version 7.4
[CmdletBinding()]
param([Parameter(Mandatory)][string]$PackagePath)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

# Inspect PE metadata only. Never import the downloaded module or load its code.
$references = @((Get-ChildItem -LiteralPath (Join-Path $PSHOME 'ref') -Filter *.dll).FullName) + @(
    [System.Reflection.Metadata.MetadataReader].Assembly.Location,
    [System.Collections.Immutable.ImmutableArray].Assembly.Location)
Add-Type -Path (Join-Path $PSScriptRoot 'ModuleApiReader.cs') -ReferencedAssemblies $references
$archive = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $PackagePath).Path)
try {
    $records = [System.Collections.Generic.List[object]]::new()
    $assemblies = [System.Collections.Generic.List[object]]::new()
    foreach ($entry in $archive.Entries) {
        # Pick one portable target per assembly, avoiding net472 duplicates.
        if ($entry.FullName -notmatch '^(bin|netcoreapp[^/]*|net[6-9][^/]*)/Microsoft\.Teams\..*\.dll$') { continue }
        if ($entry.Length -gt 128MB) { throw 'Module assembly exceeds the inspection size limit.' }
        $stream = $entry.Open()
        $memory = [System.IO.MemoryStream]::new()
        try {
            $stream.CopyTo($memory)
            $extracted = [ModuleApiReader]::Read($memory.ToArray())
            $assemblies.Add([ordered]@{assembly=$entry.FullName; extracted_methods=$extracted.Count; coverage='Static literal-route extraction; dynamic construction requires review'})
            foreach ($record in $extracted) {
                $records.Add([ordered]@{assembly=$entry.FullName; type=$record.Type; method=$record.Method; strings=$record.Strings; calls=$record.Calls})
            }
        } finally { $stream.Dispose(); $memory.Dispose() }
    }
    if ($records.Count -eq 0) { throw 'No inspectable management API metadata found; refusing an empty audit.' }
    ConvertTo-Json -InputObject ([ordered]@{records=@($records.ToArray()); assemblies=@($assemblies.ToArray())}) -Depth 8 -Compress
} finally { $archive.Dispose() }
