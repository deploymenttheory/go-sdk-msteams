# Private debug control. Stdout is a bounded private pipe; only fixed verdicts
# leave the Go harness. URI values are settings and are never HTTP destinations.
$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue';$InformationPreference='SilentlyContinue'
$WarningPreference='SilentlyContinue';$VerbosePreference='SilentlyContinue';$DebugPreference='SilentlyContinue'
$report=@{success=$false;stage='module';status=0;category='other';policy_rp_code=0;aadsts_code=0;idx_code=0;pair=$null}
$connected=$false;$certificate=$null
function ValidPair($pair){
 return $null -ne $pair -and $pair.Count -eq 2 -and $pair.Contains('enabled') -and $pair.Contains('uri') -and $pair.enabled -is [bool] -and ($null -eq $pair.uri -or $pair.uri -is [string])
}
function SamePair($left,$right){
 if(!(ValidPair $left) -or !(ValidPair $right) -or $left.enabled -ne $right.enabled){return $false}
 if($null -eq $left.uri -or $null -eq $right.uri){return $null -eq $left.uri -and $null -eq $right.uri}
 return $left.uri -ceq $right.uri
}
function ReadPair {
 $values=@(Get-CsOnlineVoicemailValidationConfiguration -Identity Global -ErrorAction Stop)
 if($values.Count -ne 1 -or [string]$values[0].Identity -cne 'Global'){throw 'Invalid projection.'}
 $enabled=$values[0].PSObject.Properties['AudioFileValidationEnabled'];$uri=$values[0].PSObject.Properties['AudioFileValidationUri']
 if($null -eq $enabled -or $null -eq $uri -or $enabled.Value -isnot [bool] -or ($null -ne $uri.Value -and $uri.Value -isnot [string])){throw 'Invalid projection.'}
 return @{enabled=$enabled.Value;uri=$uri.Value}
}
function ApplyPair($action,$original,$expected){
 $report.stage='read';$current=ReadPair
 if($action -eq 'read'){return $current}
 $report.stage='precondition'
 if($action -eq 'restore' -and (SamePair $current $original)){return $current}
 if($null -eq $original.uri){throw 'unsupported-null-binding'}
 $required=$original;$target=$original
 if($action -eq 'toggle'){$target=$expected}
 if($action -eq 'restore'){$required=$expected}
 if(!(SamePair $current $required)){throw 'Foreign current projection.'}
 $report.stage='set'
 # Both keys are ALWAYS explicitly bound. Null originals were refused above;
 # their string binding must never be guessed or substituted with empty text.
 $arguments=@{Identity='Global';AudioFileValidationEnabled=[bool]$target.enabled;AudioFileValidationUri=$target.uri;ErrorAction='Stop'}
 Set-CsOnlineVoicemailValidationConfiguration @arguments | Out-Null
 $report.stage='confirmation';$deadline=[DateTime]::UtcNow.AddSeconds(20)
 do {$actual=ReadPair;if(SamePair $actual $target){break};Start-Sleep -Milliseconds 500}while([DateTime]::UtcNow -lt $deadline)
 if(!(SamePair $actual $target)){throw 'Projection did not converge.'}
 return $actual
}
try {
 if($env:MSTEAMS_LAB_PS_VOICEMAIL_CONTROL -ne '1' -or $env:MSTEAMS_LAB_AUTH_METHOD -ne 'certificate'){throw 'Explicit control required.'}
 $request=[Console]::In.ReadToEnd() | ConvertFrom-Json -AsHashtable
 if($request.Count -ne 5 -or $request.identity -cne 'Global' -or $request.action -notin @('read','noop','toggle','restore')){throw 'Invalid request.'}
 $tenant=[Guid]::Parse($request.tenant_id).ToString();$app=[Guid]::Parse($request.app_id).ToString()
 $manifest=Join-Path $env:MSTEAMS_LAB_MODULE_PATH 'MicrosoftTeams.psd1'
 if((Import-PowerShellDataFile -LiteralPath $manifest).ModuleVersion -ne '8.1.0'){throw 'Wrong baseline.'}
 foreach($assembly in @(
  @{path='netcoreapp3.1/Microsoft.Teams.Policy.Administration.Cmdlets.Core.dll';sha256='68dbcb1f2392bc00d7f9f6ab457a6f49ef05dab387f448d39c23f455cf521e49'},
  @{path='netcoreapp3.1/Microsoft.Teams.Policy.Administration.Cmdlets.Providers.PolicyRp.dll';sha256='a5c8bc39cb6f43bd484bd6613549a6d0a2235f8d9b0b53b558828ab0aeb40e51'}
 )){if((Get-FileHash -LiteralPath (Join-Path $env:MSTEAMS_LAB_MODULE_PATH $assembly.path) -Algorithm SHA256).Hash.ToLowerInvariant() -ne $assembly.sha256){throw 'Wrong baseline.'}}
 Import-Module $manifest -Force -WarningAction SilentlyContinue
 $report.stage='identity'
 $identity=Get-Content -LiteralPath $env:MSTEAMS_LAB_IDENTITY_FILE -Raw | ConvertFrom-Json
 if([Guid]::Parse($identity.tenant_id).ToString() -ne $tenant -or [Guid]::Parse($identity.client_id).ToString() -ne $app){throw 'Binding mismatch.'}
 $s=$request.snapshot
 if($request.action -ne 'read'){
  if($null -eq $s -or $s.Count -ne 6 -or $s.version -ne 1 -or $s.identity -cne 'Global' -or [Guid]::Parse($s.tenant_id).ToString() -ne $tenant -or [Guid]::Parse($s.app_id).ToString() -ne $app -or !(ValidPair $s.original) -or !(ValidPair $s.expected) -or $s.original.enabled -eq $s.expected.enabled -or !(SamePair @{enabled=$s.original.enabled;uri=$s.expected.uri} $s.original)){throw 'Invalid snapshot.'}
 }
 $report.stage='authentication'
 $certificate=[Security.Cryptography.X509Certificates.X509Certificate2]::CreateFromPemFile($identity.certificate_file,$identity.private_key_file)
 Connect-MicrosoftTeams -Certificate $certificate -ApplicationId $app -TenantId $tenant -ErrorAction Stop -InformationAction SilentlyContinue -WarningAction SilentlyContinue | Out-Null
 $connected=$true
 $report.stage='metadata'
 $command=Get-Command Set-CsOnlineVoicemailValidationConfiguration -ErrorAction Stop
 if(!$command.Parameters.ContainsKey('Identity') -or !$command.Parameters.ContainsKey('AudioFileValidationEnabled') -or !$command.Parameters.ContainsKey('AudioFileValidationUri') -or $command.Parameters['AudioFileValidationUri'].ParameterType -ne [string] -or $command.Parameters['AudioFileValidationEnabled'].ParameterType -notin @([bool],[Nullable[bool]])){throw 'Explicit typed binding unavailable.'}
 $report.pair=ApplyPair $request.action $s.original $s.expected
 $report.success=$true;$report.stage='complete'
}catch {
 $report.pair=$null
 $text=[string]$_.ErrorDetails.Message+' '+[string]$_.Exception.Message
 if($text.Length -le 16384){
  if($text -match '(?i)\bAADSTS([0-9]{5,8})\b'){$report.aadsts_code=[int]$Matches[1]}
  if($text -match '(?i)\bIDX([0-9]{5})\b'){$report.idx_code=[int]$Matches[1]}
  if($text -match '(?i)"errorCode"\s*:\s*(40003|40301)\b'){$report.policy_rp_code=[int]$Matches[1]}
  switch -Regex ($text){
   'unsupported-null-binding'{$report.category='unsupported-null-binding';break}
   '(?i)read.only'{$report.category='read-only';break}
   '(?i)licen[sc]'{$report.category='licence';break}
   '(?i)flighting|feature.flag'{$report.category='feature-flag';break}
   '(?i)invalid (field|property|parameter)'{$report.category='invalid-field';break}
   '(?i)token|AADSTS|IDX'{$report.category='token';break}
   '(?i)permission|forbidden|not authorized|access denied'{$report.category='authorization';break}
  }
 }
 # Only a public response status, when actually present, is reported. Codes do
 # not establish a missing status; the default remains unknown zero.
 try {$status=[int]$_.Exception.Response.StatusCode;if($status -ge 100 -and $status -le 599){$report.status=$status}}catch{}
}finally {
 if($connected){Disconnect-MicrosoftTeams -Confirm:$false -ErrorAction SilentlyContinue | Out-Null}
 if($null -ne $certificate){$certificate.Dispose()}
}
[Console]::Out.Write(($report | ConvertTo-Json -Depth 8 -Compress))
