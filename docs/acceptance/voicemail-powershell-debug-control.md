# Private PowerShell voicemail Set control

This debug-branch scenario is separate from the failed native SDK update. Its
exact selector is `TestAccVoicemailValidationPowerShellSetControl`, together with
`voicemail_certificate_write_debug=true` in the existing acceptance workflow.
The certificate-owning job holds the existing tenant mutation lock, and the
ordinary secret writer is excluded. Routine CI and generic includes cannot
enable this control. No execution is claimed by this implementation.

The complete original Boolean and nullable URI must agree in independent SDK and
pinned PowerShell8.1.0 reads, with exact tenant/application/Global binding. Before
any Set, the private restore journal records both original values and the exact
owned expected pair. The first write resubmits the original pair unchanged. Only
success plus independent full readback permits the Boolean toggle. Every Set
explicitly binds the original URI string; no URI is fetched or normalized.

Null URI originals fail before any Set, with the fixed
`unsupported-null-binding` diagnostic. PowerShell's string parameter binding can
coerce null to an empty string, so this control does not guess that those values
are interchangeable. This is a control limitation and does not establish an
authorization or licence prerequisite. See Microsoft's
[PowerShell null explanation](https://learn.microsoft.com/en-us/powershell/scripting/learn/deep-dives/everything-about-null).

The registered `voicemail-ps-set-control` recovery handler validates the complete
versioned snapshot and binding. It uses a fresh bounded certificate PowerShell
process, never the denied SDK PATCH. The process independently confirms exact
original state, or restores only an exact owned expected pair; foreign URI or
Boolean state leaves the journal unresolved. Restoration confirms the complete
original projection in PowerShell and SDK reads. An interrupted run requires the
same explicit private certificate identity and pinned module to recover.

The dedicated `ps-set-control` report identifies `implementation=powershell-8.1.0`
and always has `sdk_update_qualified=false`. Its proof requires no-op, toggle and
restoration milestones, four independent comparisons and one cleaned journal.
Raw projections remain in private pipes and encrypted recovery snapshots; public
outputs contain only fixed classifications and allowlisted numeric error codes.
Missing PowerShell HTTP status remains unknown zero. Neither a successful control
nor a retained failure changes the original SDK qualification result.
