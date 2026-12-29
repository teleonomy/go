# Teleonomy Go reference

OpenAPI SHA-256: `7267f8695720f4ad0004aa487c6c8f0a9f9cf6706ef623bf53c491b8c451a4d0`

Call each method on a `*teleonomy.Client`. Pass the context, path IDs in order, then the body when shown, then the query options. Options shown with `*` can be nil. Every method returns an error last. It is `*teleonomy.Error`, cancellation, or an argument error raised before any request.

| Method | HTTP | Result | Operation ID |
|---|---|---|---|
| `Credentials.GetEncryptionKey(ctx)` | `GET /v1/encryptionKey` | `*EncryptionKey` | `teleonomy.credentials.v1.CredentialService.GetEncryptionKey` |
| `Auth.ExchangeLoginCode(ctx, body ExchangeLoginCodeRequest)` | `POST /v1/loginCodes:exchangeLoginCode` | `*ExchangeLoginCodeResponse` | `teleonomy.directory.v1.AuthService.ExchangeLoginCode` |
| `Auth.GetMe(ctx)` | `GET /v1/me` | `*Me` | `teleonomy.directory.v1.AuthService.GetMe` |
| `Auth.SignOut(ctx)` | `POST /v1/me:signOut` | `*SignOutResponse` | `teleonomy.directory.v1.AuthService.SignOut` |
| `Organizations.List(ctx, opts *ListOrganizationsOptions)` | `GET /v1/organizations` | `*ListOrganizationsResponse` | `teleonomy.directory.v1.OrganizationService.ListOrganizations` |
| `Organizations.ListItems(ctx, opts *ListOrganizationsOptions)` | Paginated helper | `iter.Seq2[Organization, error]` | |
| `Organizations.ListAll(ctx, opts *ListOrganizationsOptions)` | Paginated helper | `[]Organization` | |
| `Organizations.Create(ctx, body Organization)` | `POST /v1/organizations` | `*Organization` | `teleonomy.directory.v1.OrganizationService.CreateOrganization` |
| `Organizations.Get(ctx, organization)` | `GET /v1/organizations/{organization}` | `*Organization` | `teleonomy.directory.v1.OrganizationService.GetOrganization` |
| `Billing.Get(ctx, organization)` | `GET /v1/organizations/{organization}/billing` | `*Billing` | `teleonomy.billing.v1.BillingService.GetBilling` |
| `Billing.ConfirmCheckout(ctx, organization)` | `POST /v1/organizations/{organization}/billing:confirmCheckout` | `*Billing` | `teleonomy.billing.v1.BillingService.ConfirmCheckout` |
| `Billing.EndTrial(ctx, organization)` | `POST /v1/organizations/{organization}/billing:endTrial` | `*Billing` | `teleonomy.billing.v1.BillingService.EndTrial` |
| `Billing.OpenPortal(ctx, organization)` | `POST /v1/organizations/{organization}/billing:openPortal` | `*OpenPortalResponse` | `teleonomy.billing.v1.BillingService.OpenPortal` |
| `Billing.StartCheckout(ctx, organization, body StartCheckoutRequest)` | `POST /v1/organizations/{organization}/billing:startCheckout` | `*StartCheckoutResponse` | `teleonomy.billing.v1.BillingService.StartCheckout` |
| `Projects.GetProjectDeletion(ctx, organization, operation)` | `GET /v1/organizations/{organization}/operations/{operation}` | `*Operation` | `teleonomy.directory.v1.ProjectService.GetProjectDeletion` |
| `Projects.List(ctx, organization, opts *ListProjectsOptions)` | `GET /v1/organizations/{organization}/projects` | `*ListProjectsResponse` | `teleonomy.directory.v1.ProjectService.ListProjects` |
| `Projects.ListItems(ctx, organization, opts *ListProjectsOptions)` | Paginated helper | `iter.Seq2[Project, error]` | |
| `Projects.ListAll(ctx, organization, opts *ListProjectsOptions)` | Paginated helper | `[]Project` | |
| `Tokens.List(ctx, organization, opts *ListTokensOptions)` | `GET /v1/organizations/{organization}/tokens` | `*ListTokensResponse` | `teleonomy.directory.v1.TokenService.ListTokens` |
| `Tokens.ListItems(ctx, organization, opts *ListTokensOptions)` | Paginated helper | `iter.Seq2[Token, error]` | |
| `Tokens.ListAll(ctx, organization, opts *ListTokensOptions)` | Paginated helper | `[]Token` | |
| `Tokens.Create(ctx, organization, body Token)` | `POST /v1/organizations/{organization}/tokens` | `*Token` | `teleonomy.directory.v1.TokenService.CreateToken` |
| `Tokens.Get(ctx, organization, token)` | `GET /v1/organizations/{organization}/tokens/{token}` | `*Token` | `teleonomy.directory.v1.TokenService.GetToken` |
| `Tokens.Revoke(ctx, organization, token)` | `POST /v1/organizations/{organization}/tokens/{token}:revoke` | `*Token` | `teleonomy.directory.v1.TokenService.RevokeToken` |
| `Usage.QueryOrganizationUsage(ctx, organization, opts *QueryOrganizationUsageOptions)` | `GET /v1/organizations/{organization}:queryUsage` | `*QueryOrganizationUsageResponse` | `teleonomy.compute.v1.UsageService.QueryOrganizationUsage` |
| `Projects.Create(ctx, body Project)` | `POST /v1/projects` | `*Project` | `teleonomy.directory.v1.ProjectService.CreateProject` |
| `Projects.Get(ctx, project)` | `GET /v1/projects/{project}` | `*Project` | `teleonomy.directory.v1.ProjectService.GetProject` |
| `Projects.Delete(ctx, project, opts *DeleteProjectOptions)` | `DELETE /v1/projects/{project}` | `*Operation` | `teleonomy.directory.v1.ProjectService.DeleteProject` |
| `Credentials.List(ctx, project, opts *ListCredentialsOptions)` | `GET /v1/projects/{project}/credentials` | `*ListCredentialsResponse` | `teleonomy.credentials.v1.CredentialService.ListCredentials` |
| `Credentials.ListItems(ctx, project, opts *ListCredentialsOptions)` | Paginated helper | `iter.Seq2[Credential, error]` | |
| `Credentials.ListAll(ctx, project, opts *ListCredentialsOptions)` | Paginated helper | `[]Credential` | |
| `Credentials.Create(ctx, project, body Credential)` | `POST /v1/projects/{project}/credentials` | `*Credential` | `teleonomy.credentials.v1.CredentialService.CreateCredential` |
| `Credentials.Get(ctx, project, credential)` | `GET /v1/projects/{project}/credentials/{credential}` | `*Credential` | `teleonomy.credentials.v1.CredentialService.GetCredential` |
| `Credentials.Update(ctx, project, credential, body Credential, opts *UpdateCredentialOptions)` | `PATCH /v1/projects/{project}/credentials/{credential}` | `*Credential` | `teleonomy.credentials.v1.CredentialService.UpdateCredential` |
| `Credentials.ListEvents(ctx, project, credential, opts *ListEventsOptions)` | `GET /v1/projects/{project}/credentials/{credential}/events` | `*ListEventsResponse` | `teleonomy.credentials.v1.CredentialService.ListEvents` |
| `Credentials.ListEventsItems(ctx, project, credential, opts *ListEventsOptions)` | Paginated helper | `iter.Seq2[Event, error]` | |
| `Credentials.ListEventsAll(ctx, project, credential, opts *ListEventsOptions)` | Paginated helper | `[]Event` | |
| `Credentials.GetOAuthClient(ctx, project, credential)` | `GET /v1/projects/{project}/credentials/{credential}/oauthClient` | `*OAuthClient` | `teleonomy.credentials.v1.CredentialService.GetOauthClient` |
| `Credentials.UpdateOAuthClient(ctx, project, credential, body OAuthClient, opts *UpdateOAuthClientOptions)` | `PATCH /v1/projects/{project}/credentials/{credential}/oauthClient` | `*OAuthClient` | `teleonomy.credentials.v1.CredentialService.UpdateOauthClient` |
| `Credentials.GetOAuthFlow(ctx, project, credential, oauthFlow)` | `GET /v1/projects/{project}/credentials/{credential}/oauthFlows/{oauthFlow}` | `*OAuthFlow` | `teleonomy.credentials.v1.CredentialService.GetOauthFlow` |
| `Credentials.GetOAuthStatus(ctx, project, credential)` | `GET /v1/projects/{project}/credentials/{credential}/oauthStatus` | `*OAuthStatus` | `teleonomy.credentials.v1.CredentialService.GetOauthStatus` |
| `Credentials.ListVersions(ctx, project, credential, opts *ListVersionsOptions)` | `GET /v1/projects/{project}/credentials/{credential}/versions` | `*ListVersionsResponse` | `teleonomy.credentials.v1.CredentialService.ListVersions` |
| `Credentials.ListVersionsItems(ctx, project, credential, opts *ListVersionsOptions)` | Paginated helper | `iter.Seq2[Version, error]` | |
| `Credentials.ListVersionsAll(ctx, project, credential, opts *ListVersionsOptions)` | Paginated helper | `[]Version` | |
| `Credentials.GetVersion(ctx, project, credential, version)` | `GET /v1/projects/{project}/credentials/{credential}/versions/{version}` | `*Version` | `teleonomy.credentials.v1.CredentialService.GetVersion` |
| `Credentials.DisableVersion(ctx, project, credential, version)` | `POST /v1/projects/{project}/credentials/{credential}/versions/{version}:disable` | `*Version` | `teleonomy.credentials.v1.CredentialService.DisableVersion` |
| `Credentials.AddVersion(ctx, project, credential, body AddVersionRequest)` | `POST /v1/projects/{project}/credentials/{credential}:addVersion` | `*Version` | `teleonomy.credentials.v1.CredentialService.AddVersion` |
| `Credentials.DisconnectCredential(ctx, project, credential)` | `POST /v1/projects/{project}/credentials/{credential}:disconnect` | `*Credential` | `teleonomy.credentials.v1.CredentialService.DisconnectCredential` |
| `Credentials.UseVersion(ctx, project, credential, body UseVersionRequest)` | `POST /v1/projects/{project}/credentials/{credential}:useVersion` | `*Credential` | `teleonomy.credentials.v1.CredentialService.UseVersion` |
| `EnvironmentVariables.List(ctx, project, opts *ListEnvironmentVariablesOptions)` | `GET /v1/projects/{project}/environmentVariables` | `*ListEnvironmentVariablesResponse` | `teleonomy.compute.v1.EnvironmentVariableService.ListEnvironmentVariables` |
| `EnvironmentVariables.ListItems(ctx, project, opts *ListEnvironmentVariablesOptions)` | Paginated helper | `iter.Seq2[EnvironmentVariable, error]` | |
| `EnvironmentVariables.ListAll(ctx, project, opts *ListEnvironmentVariablesOptions)` | Paginated helper | `[]EnvironmentVariable` | |
| `EnvironmentVariables.Create(ctx, project, body EnvironmentVariable)` | `POST /v1/projects/{project}/environmentVariables` | `*EnvironmentVariable` | `teleonomy.compute.v1.EnvironmentVariableService.CreateEnvironmentVariable` |
| `EnvironmentVariables.Get(ctx, project, environmentVariable)` | `GET /v1/projects/{project}/environmentVariables/{environmentVariable}` | `*EnvironmentVariable` | `teleonomy.compute.v1.EnvironmentVariableService.GetEnvironmentVariable` |
| `EnvironmentVariables.Delete(ctx, project, environmentVariable)` | `DELETE /v1/projects/{project}/environmentVariables/{environmentVariable}` | none | `teleonomy.compute.v1.EnvironmentVariableService.DeleteEnvironmentVariable` |
| `EnvironmentVariables.Update(ctx, project, environmentVariable, body EnvironmentVariable, opts *UpdateEnvironmentVariableOptions)` | `PATCH /v1/projects/{project}/environmentVariables/{environmentVariable}` | `*EnvironmentVariable` | `teleonomy.compute.v1.EnvironmentVariableService.UpdateEnvironmentVariable` |
| `Functions.List(ctx, project, opts *ListFunctionsOptions)` | `GET /v1/projects/{project}/functions` | `*ListFunctionsResponse` | `teleonomy.functions.v1.FunctionsService.ListFunctions` (alpha) |
| `Functions.ListItems(ctx, project, opts *ListFunctionsOptions)` | Paginated helper | `iter.Seq2[Function, error]` | |
| `Functions.ListAll(ctx, project, opts *ListFunctionsOptions)` | Paginated helper | `[]Function` | |
| `Functions.Create(ctx, project, body Function)` | `POST /v1/projects/{project}/functions` | `*Function` | `teleonomy.functions.v1.FunctionsService.CreateFunction` (alpha) |
| `Functions.Get(ctx, project, function)` | `GET /v1/projects/{project}/functions/{function}` | `*Function` | `teleonomy.functions.v1.FunctionsService.GetFunction` (alpha) |
| `Functions.Delete(ctx, project, function)` | `DELETE /v1/projects/{project}/functions/{function}` | none | `teleonomy.functions.v1.FunctionsService.DeleteFunction` (alpha) |
| `Functions.Update(ctx, project, function, body Function, opts *UpdateFunctionOptions)` | `PATCH /v1/projects/{project}/functions/{function}` | `*Function` | `teleonomy.functions.v1.FunctionsService.UpdateFunction` (alpha) |
| `Functions.ListRuns(ctx, project, function, opts *ListRunsOptions)` | `GET /v1/projects/{project}/functions/{function}/runs` | `*ListRunsResponse` | `teleonomy.functions.v1.FunctionsService.ListRuns` (alpha) |
| `Functions.ListRunsItems(ctx, project, function, opts *ListRunsOptions)` | Paginated helper | `iter.Seq2[Run, error]` | |
| `Functions.ListRunsAll(ctx, project, function, opts *ListRunsOptions)` | Paginated helper | `[]Run` | |
| `Functions.GetRun(ctx, project, function, run)` | `GET /v1/projects/{project}/functions/{function}/runs/{run}` | `*Run` | `teleonomy.functions.v1.FunctionsService.GetRun` (alpha) |
| `Functions.WaitRun(ctx, project, function, run, body WaitRunRequest)` | `POST /v1/projects/{project}/functions/{function}/runs/{run}:wait` | `*Run` | `teleonomy.functions.v1.FunctionsService.WaitRun` (alpha) |
| `Functions.Call(ctx, project, function, body CallFunctionRequest)` | `POST /v1/projects/{project}/functions/{function}:call` | `*Run` | `teleonomy.functions.v1.FunctionsService.CallFunction` (alpha) |
| `Functions.Invoke(ctx, project, function, body InvokeFunctionRequest)` | `POST /v1/projects/{project}/functions/{function}:invoke` | `*Run` | `teleonomy.functions.v1.FunctionsService.InvokeFunction` (alpha) |
| `Identities.List(ctx, project, opts *ListIdentitiesOptions)` | `GET /v1/projects/{project}/identities` | `*ListIdentitiesResponse` | `teleonomy.directory.v1.ProjectIdentityService.ListIdentities` |
| `Identities.ListItems(ctx, project, opts *ListIdentitiesOptions)` | Paginated helper | `iter.Seq2[Identity, error]` | |
| `Identities.ListAll(ctx, project, opts *ListIdentitiesOptions)` | Paginated helper | `[]Identity` | |
| `Identities.Create(ctx, project, body AccessIdentity)` | `POST /v1/projects/{project}/identities` | `*AccessIdentity` | `teleonomy.identities.v1.IdentityService.CreateIdentity` |
| `Identities.Get(ctx, project, identity)` | `GET /v1/projects/{project}/identities/{identity}` | `*Identity` | `teleonomy.directory.v1.ProjectIdentityService.GetIdentity` |
| `Identities.Delete(ctx, project, identity)` | `DELETE /v1/projects/{project}/identities/{identity}` | none | `teleonomy.directory.v1.ProjectIdentityService.DeleteIdentity` |
| `Identities.GetAccess(ctx, project, identity)` | `GET /v1/projects/{project}/identities/{identity}/access` | `*Access` | `teleonomy.identities.v1.IdentityService.GetAccess` |
| `Identities.UpdateAccess(ctx, project, identity, body Access, opts *UpdateAccessOptions)` | `PATCH /v1/projects/{project}/identities/{identity}/access` | `*Access` | `teleonomy.identities.v1.IdentityService.UpdateAccess` |
| `Identities.DisableIdentity(ctx, project, identity)` | `POST /v1/projects/{project}/identities/{identity}:disable` | `*AccessIdentity` | `teleonomy.identities.v1.IdentityService.DisableIdentity` |
| `Machines.List(ctx, project, opts *ListMachinesOptions)` | `GET /v1/projects/{project}/machines` | `*ListMachinesResponse` | `teleonomy.compute.v1.MachineService.ListMachines` |
| `Machines.ListItems(ctx, project, opts *ListMachinesOptions)` | Paginated helper | `iter.Seq2[Machine, error]` | |
| `Machines.ListAll(ctx, project, opts *ListMachinesOptions)` | Paginated helper | `[]Machine` | |
| `Machines.Create(ctx, project, body Machine)` | `POST /v1/projects/{project}/machines` | `*Machine` | `teleonomy.compute.v1.MachineService.CreateMachine` |
| `Machines.Get(ctx, project, machine)` | `GET /v1/projects/{project}/machines/{machine}` | `*Machine` | `teleonomy.compute.v1.MachineService.GetMachine` |
| `Machines.Delete(ctx, project, machine)` | `DELETE /v1/projects/{project}/machines/{machine}` | `*Machine` | `teleonomy.compute.v1.MachineService.DeleteMachine` |
| `Machines.Update(ctx, project, machine, body Machine, opts *UpdateMachineOptions)` | `PATCH /v1/projects/{project}/machines/{machine}` | `*Machine` | `teleonomy.compute.v1.MachineService.UpdateMachine` |
| `AgentConfig.Get(ctx, project, machine)` | `GET /v1/projects/{project}/machines/{machine}/agentConfig` | `*AgentConfig` | `teleonomy.agents.v1.AgentConfigService.GetAgentConfig` (alpha) |
| `AgentConfig.Update(ctx, project, machine, body AgentConfig, opts *UpdateAgentConfigOptions)` | `PATCH /v1/projects/{project}/machines/{machine}/agentConfig` | `*AgentConfig` | `teleonomy.agents.v1.AgentConfigService.UpdateAgentConfig` (alpha) |
| `Machines.ListMachineFiles(ctx, project, machine, opts *ListMachineFilesOptions)` | `GET /v1/projects/{project}/machines/{machine}/files` | `*ListMachineFilesResponse` | `teleonomy.compute.v1.MachineService.ListMachineFiles` |
| `Machines.ListMachineFilesItems(ctx, project, machine, opts *ListMachineFilesOptions)` | Paginated helper | `iter.Seq2[MachineFile, error]` | |
| `Machines.ListMachineFilesAll(ctx, project, machine, opts *ListMachineFilesOptions)` | Paginated helper | `[]MachineFile` | |
| `Machines.ListProcesses(ctx, project, machine)` | `GET /v1/projects/{project}/machines/{machine}/processes` | `*ListProcessesResponse` | `teleonomy.compute.v1.MachineService.ListProcesses` |
| `Sessions.List(ctx, project, machine, opts *ListSessionsOptions)` | `GET /v1/projects/{project}/machines/{machine}/sessions` | `*ListSessionsResponse` | `teleonomy.sessions.v1.SessionService.ListSessions` |
| `Sessions.ListItems(ctx, project, machine, opts *ListSessionsOptions)` | Paginated helper | `iter.Seq2[Session, error]` | |
| `Sessions.ListAll(ctx, project, machine, opts *ListSessionsOptions)` | Paginated helper | `[]Session` | |
| `Sessions.Get(ctx, project, machine, session)` | `GET /v1/projects/{project}/machines/{machine}/sessions/{session}` | `*Session` | `teleonomy.sessions.v1.SessionService.GetSession` |
| `Sessions.Update(ctx, project, machine, session, body Session, opts *UpdateSessionOptions)` | `PATCH /v1/projects/{project}/machines/{machine}/sessions/{session}` | `*Session` | `teleonomy.sessions.v1.SessionService.UpdateSession` |
| `Sessions.ListRecords(ctx, project, machine, session, opts *ListRecordsOptions)` | `GET /v1/projects/{project}/machines/{machine}/sessions/{session}/records` | `*ListRecordsResponse` | `teleonomy.sessions.v1.SessionService.ListRecords` |
| `Sessions.ListRecordsItems(ctx, project, machine, session, opts *ListRecordsOptions)` | Paginated helper | `iter.Seq2[Record, error]` | |
| `Sessions.ListRecordsAll(ctx, project, machine, session, opts *ListRecordsOptions)` | Paginated helper | `[]Record` | |
| `Sessions.GetRecord(ctx, project, machine, session, record)` | `GET /v1/projects/{project}/machines/{machine}/sessions/{session}/records/{record}` | `*Record` | `teleonomy.sessions.v1.SessionService.GetRecord` |
| `Sessions.ListTurns(ctx, project, machine, session, opts *ListTurnsOptions)` | `GET /v1/projects/{project}/machines/{machine}/sessions/{session}/turns` | `*ListTurnsResponse` | `teleonomy.sessions.v1.SessionService.ListTurns` |
| `Sessions.ListTurnsItems(ctx, project, machine, session, opts *ListTurnsOptions)` | Paginated helper | `iter.Seq2[Turn, error]` | |
| `Sessions.ListTurnsAll(ctx, project, machine, session, opts *ListTurnsOptions)` | Paginated helper | `[]Turn` | |
| `Sessions.GetTurn(ctx, project, machine, session, turn)` | `GET /v1/projects/{project}/machines/{machine}/sessions/{session}/turns/{turn}` | `*Turn` | `teleonomy.sessions.v1.SessionService.GetTurn` |
| `Sessions.CancelTurn(ctx, project, machine, session, body CancelTurnRequest)` | `POST /v1/projects/{project}/machines/{machine}/sessions/{session}:cancelTurn` | `*CancelTurnResponse` | `teleonomy.sessions.v1.SessionService.CancelTurn` |
| `Sessions.TakeSession(ctx, project, machine, session)` | `POST /v1/projects/{project}/machines/{machine}/sessions/{session}:take` | `*Session` | `teleonomy.sessions.v1.SessionService.TakeSession` |
| `Sessions.SendMessage(ctx, project, machine, body SendMessageRequest)` | `POST /v1/projects/{project}/machines/{machine}/sessions:sendMessage` | `*SendMessageResponse` | `teleonomy.sessions.v1.SessionService.SendMessage` |
| `Machines.AddMachineFolder(ctx, project, machine, body AddMachineFolderRequest)` | `POST /v1/projects/{project}/machines/{machine}:addFolder` | `*AddMachineFolderResponse` | `teleonomy.compute.v1.MachineService.AddMachineFolder` |
| `Machines.AttachVolume(ctx, project, machine, body AttachVolumeRequest)` | `POST /v1/projects/{project}/machines/{machine}:attachVolume` | `*Machine` | `teleonomy.compute.v1.MachineService.AttachVolume` |
| `Machines.DetachVolume(ctx, project, machine, body DetachVolumeRequest)` | `POST /v1/projects/{project}/machines/{machine}:detachVolume` | `*Machine` | `teleonomy.compute.v1.MachineService.DetachVolume` |
| `Machines.DownloadMachineFile(ctx, project, machine, opts DownloadMachineFileOptions)` | `GET /v1/projects/{project}/machines/{machine}:downloadFile` | `*DownloadMachineFileResponse` | `teleonomy.compute.v1.MachineService.DownloadMachineFile` |
| `Machines.Expunge(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:expunge` | none | `teleonomy.compute.v1.MachineService.ExpungeMachine` |
| `Machines.GenerateTunnelTicket(ctx, project, machine, body GenerateTunnelTicketRequest)` | `POST /v1/projects/{project}/machines/{machine}:generateTunnelTicket` | `*GenerateTunnelTicketResponse` | `teleonomy.compute.v1.MachineService.GenerateTunnelTicket` |
| `Machines.QueryMachineUsage(ctx, project, machine, opts *QueryMachineUsageOptions)` | `GET /v1/projects/{project}/machines/{machine}:queryUsage` | `*QueryMachineUsageResponse` | `teleonomy.compute.v1.MachineService.QueryMachineUsage` |
| `Machines.RemoveMachineFile(ctx, project, machine, body RemoveMachineFileRequest)` | `POST /v1/projects/{project}/machines/{machine}:removeFile` | `*RemoveMachineFileResponse` | `teleonomy.compute.v1.MachineService.RemoveMachineFile` |
| `Machines.Start(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:start` | `*Machine` | `teleonomy.compute.v1.MachineService.StartMachine` |
| `Machines.Stop(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:stop` | `*Machine` | `teleonomy.compute.v1.MachineService.StopMachine` |
| `Machines.Suspend(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:suspend` | `*Machine` | `teleonomy.compute.v1.MachineService.SuspendMachine` |
| `Machines.Undelete(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:undelete` | `*Machine` | `teleonomy.compute.v1.MachineService.UndeleteMachine` |
| `Machines.Wake(ctx, project, machine)` | `POST /v1/projects/{project}/machines/{machine}:wake` | `*Machine` | `teleonomy.compute.v1.MachineService.WakeMachine` |
| `Machines.WriteMachineFile(ctx, project, machine, body WriteMachineFileRequest)` | `POST /v1/projects/{project}/machines/{machine}:writeFile` | `*WriteMachineFileResponse` | `teleonomy.compute.v1.MachineService.WriteMachineFile` |
| `NetworkPolicy.Get(ctx, project)` | `GET /v1/projects/{project}/networkPolicy` | `*NetworkPolicy` | `teleonomy.network.v1.NetworkPolicyService.GetNetworkPolicy` |
| `NetworkPolicy.Update(ctx, project, body NetworkPolicy, opts *UpdateNetworkPolicyOptions)` | `PATCH /v1/projects/{project}/networkPolicy` | `*NetworkPolicy` | `teleonomy.network.v1.NetworkPolicyService.UpdateNetworkPolicy` |
| `NetworkPolicy.ValidateNetworkPolicy(ctx, project, body ValidateNetworkPolicyRequest)` | `POST /v1/projects/{project}/networkPolicy:validate` | `*ValidateNetworkPolicyResponse` | `teleonomy.network.v1.NetworkPolicyService.ValidateNetworkPolicy` |
| `Skills.List(ctx, project, opts *ListSkillsOptions)` | `GET /v1/projects/{project}/skills` | `*ListSkillsResponse` | `teleonomy.agents.v1.SkillService.ListSkills` (alpha) |
| `Skills.ListItems(ctx, project, opts *ListSkillsOptions)` | Paginated helper | `iter.Seq2[Skill, error]` | |
| `Skills.ListAll(ctx, project, opts *ListSkillsOptions)` | Paginated helper | `[]Skill` | |
| `Skills.Create(ctx, project, body Skill, opts *CreateSkillOptions)` | `POST /v1/projects/{project}/skills` | `*Skill` | `teleonomy.agents.v1.SkillService.CreateSkill` (alpha) |
| `Skills.Get(ctx, project, skill)` | `GET /v1/projects/{project}/skills/{skill}` | `*Skill` | `teleonomy.agents.v1.SkillService.GetSkill` (alpha) |
| `Skills.Delete(ctx, project, skill)` | `DELETE /v1/projects/{project}/skills/{skill}` | none | `teleonomy.agents.v1.SkillService.DeleteSkill` (alpha) |
| `Skills.Update(ctx, project, skill, body Skill, opts *UpdateSkillOptions)` | `PATCH /v1/projects/{project}/skills/{skill}` | `*Skill` | `teleonomy.agents.v1.SkillService.UpdateSkill` (alpha) |
| `Skills.ListSkillRevisions(ctx, project, skill, opts *ListSkillRevisionsOptions)` | `GET /v1/projects/{project}/skills/{skill}/revisions` | `*ListSkillRevisionsResponse` | `teleonomy.agents.v1.SkillService.ListSkillRevisions` (alpha) |
| `Skills.ListSkillRevisionsItems(ctx, project, skill, opts *ListSkillRevisionsOptions)` | Paginated helper | `iter.Seq2[SkillRevision, error]` | |
| `Skills.ListSkillRevisionsAll(ctx, project, skill, opts *ListSkillRevisionsOptions)` | Paginated helper | `[]SkillRevision` | |
| `Skills.GetSkillRevision(ctx, project, skill, revision, opts *GetSkillRevisionOptions)` | `GET /v1/projects/{project}/skills/{skill}/revisions/{revision}` | `*SkillRevision` | `teleonomy.agents.v1.SkillService.GetSkillRevision` (alpha) |
| `SSHKeys.List(ctx, project, opts *ListSSHKeysOptions)` | `GET /v1/projects/{project}/sshKeys` | `*ListSSHKeysResponse` | `teleonomy.compute.v1.SshKeyService.ListSshKeys` |
| `SSHKeys.ListItems(ctx, project, opts *ListSSHKeysOptions)` | Paginated helper | `iter.Seq2[SSHKey, error]` | |
| `SSHKeys.ListAll(ctx, project, opts *ListSSHKeysOptions)` | Paginated helper | `[]SSHKey` | |
| `SSHKeys.Create(ctx, project, body SSHKey)` | `POST /v1/projects/{project}/sshKeys` | `*SSHKey` | `teleonomy.compute.v1.SshKeyService.CreateSshKey` |
| `SSHKeys.Get(ctx, project, sshKey)` | `GET /v1/projects/{project}/sshKeys/{sshKey}` | `*SSHKey` | `teleonomy.compute.v1.SshKeyService.GetSshKey` |
| `SSHKeys.Delete(ctx, project, sshKey)` | `DELETE /v1/projects/{project}/sshKeys/{sshKey}` | none | `teleonomy.compute.v1.SshKeyService.DeleteSshKey` |
| `Volumes.List(ctx, project, opts *ListVolumesOptions)` | `GET /v1/projects/{project}/volumes` | `*ListVolumesResponse` | `teleonomy.compute.v1.VolumeService.ListVolumes` |
| `Volumes.ListItems(ctx, project, opts *ListVolumesOptions)` | Paginated helper | `iter.Seq2[Volume, error]` | |
| `Volumes.ListAll(ctx, project, opts *ListVolumesOptions)` | Paginated helper | `[]Volume` | |
| `Volumes.Create(ctx, project, body Volume)` | `POST /v1/projects/{project}/volumes` | `*Volume` | `teleonomy.compute.v1.VolumeService.CreateVolume` |
| `Volumes.Get(ctx, project, volume)` | `GET /v1/projects/{project}/volumes/{volume}` | `*Volume` | `teleonomy.compute.v1.VolumeService.GetVolume` |
| `Volumes.Delete(ctx, project, volume)` | `DELETE /v1/projects/{project}/volumes/{volume}` | none | `teleonomy.compute.v1.VolumeService.DeleteVolume` |
| `Volumes.Update(ctx, project, volume, body Volume, opts *UpdateVolumeOptions)` | `PATCH /v1/projects/{project}/volumes/{volume}` | `*Volume` | `teleonomy.compute.v1.VolumeService.UpdateVolume` |
| `Volumes.ListFiles(ctx, project, volume, opts *ListFilesOptions)` | `GET /v1/projects/{project}/volumes/{volume}/files` | `*ListFilesResponse` | `teleonomy.compute.v1.VolumeService.ListFiles` |
| `Volumes.ListFilesItems(ctx, project, volume, opts *ListFilesOptions)` | Paginated helper | `iter.Seq2[File, error]` | |
| `Volumes.ListFilesAll(ctx, project, volume, opts *ListFilesOptions)` | Paginated helper | `[]File` | |
| `Volumes.AddFolder(ctx, project, volume, body AddFolderRequest)` | `POST /v1/projects/{project}/volumes/{volume}:addFolder` | `*AddFolderResponse` | `teleonomy.compute.v1.VolumeService.AddFolder` |
| `Volumes.GenerateFileURI(ctx, project, volume, body GenerateFileURIRequest)` | `POST /v1/projects/{project}/volumes/{volume}:generateFileUri` | `*GenerateFileURIResponse` | `teleonomy.compute.v1.VolumeService.GenerateFileUri` |
| `Volumes.RemoveFile(ctx, project, volume, body RemoveFileRequest)` | `POST /v1/projects/{project}/volumes/{volume}:removeFile` | `*RemoveFileResponse` | `teleonomy.compute.v1.VolumeService.RemoveFile` |
| `Projects.PreviewProjectDeletion(ctx, project)` | `GET /v1/projects/{project}:previewDelete` | `*PreviewProjectDeletionResponse` | `teleonomy.directory.v1.ProjectService.PreviewProjectDeletion` |
| `Usage.QueryProjectUsage(ctx, project, opts *QueryProjectUsageOptions)` | `GET /v1/projects/{project}:queryUsage` | `*QueryProjectUsageResponse` | `teleonomy.compute.v1.UsageService.QueryProjectUsage` |
| `Providers.List(ctx, opts *ListProvidersOptions)` | `GET /v1/providers` | `*ListProvidersResponse` | `teleonomy.credentials.v1.ProviderService.ListProviders` |
| `Providers.ListItems(ctx, opts *ListProvidersOptions)` | Paginated helper | `iter.Seq2[Provider, error]` | |
| `Providers.ListAll(ctx, opts *ListProvidersOptions)` | Paginated helper | `[]Provider` | |
