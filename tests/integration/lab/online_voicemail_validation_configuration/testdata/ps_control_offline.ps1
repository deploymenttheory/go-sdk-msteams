param([Parameter(Mandatory=$true)][string]$ControlPath)
$ErrorActionPreference='Stop'
# Parse only OUR script's four ordinary functions. Module/authentication and the
# entrypoint are never evaluated; the cmdlets below are in-memory test doubles.
$tokens=$null;$errors=$null
$ast=[Management.Automation.Language.Parser]::ParseFile($ControlPath,[ref]$tokens,[ref]$errors)
if($errors.Count -ne 0){throw 'Control syntax invalid.'}
$functions=@($ast.EndBlock.Statements | Where-Object {$_ -is [Management.Automation.Language.FunctionDefinitionAst]})
if($functions.Count -ne 4){throw 'Unexpected control functions.'}
. ([ScriptBlock]::Create(($functions | ForEach-Object {$_.Extent.Text}) -join "`n"))
$script:report=@{};$script:state=$null;$script:calls=0;$script:mode='ok'
function Get-CsOnlineVoicemailValidationConfiguration {
 param($Identity)
 if($Identity -cne 'Global'){throw 'Wrong target.'}
 [PSCustomObject]@{Identity='Global';AudioFileValidationEnabled=$script:state.enabled;AudioFileValidationUri=$script:state.uri}
}
function Set-CsOnlineVoicemailValidationConfiguration {
 param($Identity,[bool]$AudioFileValidationEnabled,[AllowNull()][string]$AudioFileValidationUri)
 if($Identity -cne 'Global' -or !$PSBoundParameters.ContainsKey('AudioFileValidationUri') -or !$PSBoundParameters.ContainsKey('AudioFileValidationEnabled')){throw 'Unbound field.'}
 $script:calls++
 if($script:mode -eq 'deny'){throw 'Forbidden.'}
 $script:state=@{enabled=$AudioFileValidationEnabled;uri=$AudioFileValidationUri}
 if($script:mode -eq 'lost'){throw 'Lost response.'}
}
$cases=0
foreach($uri in @('HTTPS://example.invalid/KeepCase?x=1')){
 $original=@{enabled=$true;uri=$uri};$expected=@{enabled=$false;uri=$uri}
 $script:state=$original;$script:calls=0;$script:mode='ok'
 $actual=ApplyPair noop $original $expected
 if(!(SamePair $actual $original) -or $script:calls -ne 1){throw 'No-op failed.'}
 $actual=ApplyPair toggle $original $expected
 if(!(SamePair $actual $expected) -or $script:calls -ne 2){throw 'Toggle failed.'}
 $actual=ApplyPair restore $original $expected
 if(!(SamePair $actual $original) -or $script:calls -ne 3){throw 'Restore failed.'}
 $cases++
}
$original=@{enabled=$true;uri=$null};$expected=@{enabled=$false;uri=$null}
$script:state=$original;$script:calls=0;$script:mode='ok'
foreach($action in @('noop','toggle')){$failed=$false;try {ApplyPair $action $original $expected|Out-Null}catch{$failed=$true};if(!$failed -or $script:calls -ne 0){throw 'Null URI setter invoked.'}}
$script:state=$expected;$failed=$false;try {ApplyPair restore $original $expected|Out-Null}catch{$failed=$true}
if(!$failed -or $script:calls -ne 0){throw 'Null URI restoration setter invoked.'}
$script:state=$original;$actual=ApplyPair restore $original $expected
if(!(SamePair $actual $original) -or $script:calls -ne 0){throw 'Already-original null URI was written.'};$cases++
$original=@{enabled=$true;uri='HTTPS://example.invalid/KeepCase?x=1'};$expected=@{enabled=$false;uri=$original.uri}
$script:state=$original;$script:calls=0;$script:mode='deny';$failed=$false
try {ApplyPair noop $original $expected | Out-Null}catch{$failed=$true}
if(!$failed -or $script:calls -ne 1 -or !(SamePair $script:state $original)){throw 'Denied no-op did not stop.'};$cases++
$script:state=$expected;$script:state=@{enabled=$false;uri='https://example.invalid/Foreign'};$script:calls=0;$script:mode='ok';$failed=$false
try {ApplyPair restore $original $expected | Out-Null}catch{$failed=$true}
if(!$failed -or $script:calls -ne 0){throw 'Foreign URI overwritten.'};$cases++
$script:state=$original;$script:calls=0;$script:mode='lost';$failed=$false
try {ApplyPair toggle $original $expected | Out-Null}catch{$failed=$true}
if(!$failed -or !(SamePair $script:state $expected)){throw 'Lost toggle not simulated.'}
$script:mode='ok';$actual=ApplyPair restore $original $expected
if(!(SamePair $actual $original) -or $script:calls -ne 2){throw 'Lost response recovery failed.'};$cases++
$script:state=$original;$script:calls=0;$actual=ApplyPair restore $original $expected
if(!(SamePair $actual $original) -or $script:calls -ne 0){throw 'Original state unnecessarily written.'};$cases++
if((ValidPair @{enabled=$true}) -or (SamePair @{enabled=$true;uri=$null} @{enabled=$true;uri='' })){throw 'Missing/null URI conflated.'};$cases++
[Console]::Out.Write((@{success=$true;cases=$cases}|ConvertTo-Json -Compress))
