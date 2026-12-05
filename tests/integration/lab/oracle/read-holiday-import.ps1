# Read-only pinned oracle for the owned holiday import. No import or write cmdlet.
function ConvertTo-HolidayImportBoundary {
    param([object]$Value)
    $culture=[Globalization.CultureInfo]::InvariantCulture
    if($Value -is [datetime]){
        return $Value.ToString('yyyy-MM-ddTHH:mm:ss',$culture)
    }
    if($Value -isnot [string]){throw 'Unsupported holiday range representation'}
    $date=[datetime]::ParseExact($Value,[string[]]@('yyyy-MM-ddTHH:mm:ss','dd/MM/yyyy HH:mm'),$culture,[Globalization.DateTimeStyles]::None)
    return $date.ToString('yyyy-MM-ddTHH:mm:ss',$culture)
}

$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
$InformationPreference='SilentlyContinue'
$WarningPreference='SilentlyContinue'
$VerbosePreference='SilentlyContinue'
$connected=$false
$certificate=$null
$report=@{success=$false}
try{
    if($env:MSTEAMS_LAB_READ_ONLY -ne '1' -or $env:MSTEAMS_LAB_POWERSHELL_ORACLE -ne '1'){throw 'Explicit read oracle required'}
    $mode=$env:MSTEAMS_LAB_HOLIDAY_IMPORT_MODE
    if($mode -notin @('baseline','imported')){throw 'Oracle mode required'}
    $name=$env:MSTEAMS_LAB_AUTO_ATTENDANT_FIXTURE
    $id=$env:MSTEAMS_LAB_AUTO_ATTENDANT_ID
    $scheduleName=$env:MSTEAMS_LAB_SCHEDULE_FIXTURE
    $scheduleId=$env:MSTEAMS_LAB_SCHEDULE_ID
    if($name -notmatch '^(msteams-sdk-[a-z2-7]{26,64})-attendant$'){throw 'Owned attendant required'}
    if($scheduleName -ne ($Matches[1]+'-import-fixed')){throw 'Same-run schedule required'}
    if($id -notmatch '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'){throw 'Attendant identity required'}
    if($mode -eq 'imported' -and $scheduleId -notmatch '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'){throw 'Schedule identity required'}
    $module=$env:MSTEAMS_LAB_MODULE_PATH
    if((Import-PowerShellDataFile -LiteralPath (Join-Path $module 'MicrosoftTeams.psd1')).ModuleVersion -ne '8.1.0'){throw 'Wrong module baseline'}
    $assembly=Join-Path $module 'bin/Microsoft.Teams.ConfigAPI.Cmdlets.private.dll'
    if((Get-FileHash -LiteralPath $assembly -Algorithm SHA256).Hash.ToLowerInvariant() -ne '8b7ccef9361ee1ffeaf05b79a2638f6a6b8ace39bba034edc630e0415e95ccb6'){throw 'Wrong module assembly'}
    $identity=Get-Content -LiteralPath $env:MSTEAMS_LAB_IDENTITY_FILE -Raw | ConvertFrom-Json
    Import-Module (Join-Path $module 'MicrosoftTeams.psd1') -Force -WarningAction SilentlyContinue
    $tenant=[Guid]::Parse($identity.tenant_id).ToString()
    if($env:MSTEAMS_LAB_AUTH_METHOD -eq 'client-secret'){
        $tokens=@()
        foreach($scope in @('https://graph.microsoft.com/.default','48ac35b8-9aa8-4d74-927d-1f4a14a0b239/.default')){
            $token=Invoke-RestMethod -Method Post -Uri "https://login.microsoftonline.com/$tenant/oauth2/v2.0/token" -Body @{grant_type='client_credentials';client_id=$identity.client_id;client_secret=$identity.client_secret;scope=$scope}
            $tokens+= $token.access_token
        }
        Connect-MicrosoftTeams -AccessTokens $tokens -ErrorAction Stop -InformationAction SilentlyContinue -WarningAction SilentlyContinue | Out-Null
    }elseif([string]::IsNullOrEmpty($env:MSTEAMS_LAB_AUTH_METHOD) -or $env:MSTEAMS_LAB_AUTH_METHOD -eq 'certificate'){
        $certificate=[Security.Cryptography.X509Certificates.X509Certificate2]::CreateFromPemFile($identity.certificate_file,$identity.private_key_file)
        Connect-MicrosoftTeams -Certificate $certificate -ApplicationId $identity.client_id -TenantId $tenant -ErrorAction Stop -InformationAction SilentlyContinue -WarningAction SilentlyContinue | Out-Null
    }else{throw 'Unknown auth method.'}
    $connected=$true
    $attendant=Get-CsAutoAttendant -Identity $id -ErrorAction Stop
    if($attendant.Name -ne $name -or [string]$attendant.Id -ne $id){throw 'Not the owned attendant'}
    $holidays=@(Get-CsAutoAttendantHolidays -Identity $id -Years 2028 -ErrorAction Stop)
    $flows=@($attendant.CallFlows | Where-Object {$null -ne $_})
    $links=@($attendant.CallHandlingAssociations | Where-Object {$null -ne $_})
    $report=@{success=$true;attendant_id=[string]$attendant.Id;attendant_name=[string]$attendant.Name;holiday_count=$holidays.Count;flow_count=$flows.Count;association_count=$links.Count;application_count=@($attendant.ApplicationInstances | Where-Object {$null -ne $_}).Count}
    if($mode -eq 'baseline'){
        if($holidays.Count -ne 0 -or $flows.Count -ne 0 -or $links.Count -ne 0){throw 'Baseline not empty'}
    }else{
        if($holidays.Count -ne 1 -or $flows.Count -ne 1 -or $links.Count -ne 1){throw 'Import cardinality differs'}
        $schedule=Get-CsOnlineSchedule -Id $scheduleId -ErrorAction Stop
        if($schedule.Name -ne $scheduleName -or [string]$schedule.Id -ne $scheduleId -or [string]$schedule.Type -ne 'Fixed'){throw 'Not the owned schedule'}
        $associations=@($schedule.AssociatedConfigurationIds)
        if($associations.Count -ne 1 -or [string]$associations[0] -ne $id){throw 'Schedule association differs'}
        $ranges=@($schedule.FixedSchedule.DateTimeRanges)
        $holidayRanges=@($holidays[0].DateTimeRanges)
        if($ranges.Count -ne 1 -or $holidayRanges.Count -ne 1){throw 'Range count differs'}
        $start=ConvertTo-HolidayImportBoundary $ranges[0].Start
        $end=ConvertTo-HolidayImportBoundary $ranges[0].End
        if((ConvertTo-HolidayImportBoundary $holidayRanges[0].Start) -ne $start -or (ConvertTo-HolidayImportBoundary $holidayRanges[0].End) -ne $end){throw 'Holiday range differs'}
        $flow=$flows[0]
        $options=@($flow.Menu.MenuOptions)
        if($holidays[0].Name -ne $scheduleName -or $flow.Name -ne $scheduleName -or [string]$holidays[0].CallFlow.Id -ne [string]$flow.Id -or $options.Count -ne 1 -or @($flow.Menu.Prompts | Where-Object {$null -ne $_}).Count -ne 0 -or $null -ne $options[0].CallTarget){throw 'Holiday flow differs'}
        if([string]$links[0].Type -ne 'Holiday' -or -not $links[0].Enabled -or [string]$links[0].ScheduleId -ne $scheduleId -or [string]$links[0].CallFlowId -ne [string]$flow.Id){throw 'Holiday association differs'}
        $report.schedule_id=[string]$schedule.Id
        $report.schedule_name=[string]$schedule.Name
        $report.flow_id=[string]$flow.Id
        $report.start=$start
        $report.end=$end
        $report.greeting_count=@($flow.Greetings | Where-Object {$null -ne $_}).Count
        $report.action=[string]$options[0].Action
        $report.dtmf=[string]$options[0].DtmfResponse
    }
}catch{
    $report=@{success=$false}
}finally{
    if($connected){Disconnect-MicrosoftTeams -Confirm:$false -ErrorAction SilentlyContinue | Out-Null}
    if($null -ne $certificate){$certificate.Dispose()}
}
[Console]::Out.Write(($report|ConvertTo-Json -Depth 8 -Compress))
