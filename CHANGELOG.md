# Changelog

## [2.27.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.26.0...v2.27.0) (2026-12-22)

### Features

* **api:** add schema_enforcement_failed to the beta stop_details types
* **api:** add support for Claude Tag Bundle credentials and domains
* **api:** add support for creating and renaming Claude Tag Bundles
* **api:** add support for resumption and server timeouts

  Send the `resumption-2026-10-08` beta and enable `resumption` to continue a response that stopped at a limit. `server_timeout_minutes` sets how long the server works on a request. In the beta types, `stop_details` is now a union, so check its type before reading a refusal's fields.

* **client:** add betaresumption.WithResumes and ResumeIf, which continue a turn that stops early
* **threads:** resume stopped turns in threads and tool runners


### Bug Fixes

* **client:** hide the methods that a cloud platform lacks from its client
* **tools:** continue a paused turn before a new tool runner sends tool changes or a compaction


### Chores

* **docs:** describe how analytics reports round date ranges
* **internal:** keep the AWS client's refused requests as they are in released versions


### Documentation

* **api:** describe who can set Workspace safeguards_storage to none
* **api:** say when analytics reports withhold a former member's email address
* use Claude Opus 5.6 and Sonnet 5.6 in examples

## [2.26.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.25.0...v2.26.0) (2026-12-21)

### Features

* **api:** add claude-opus-5-6, claude-sonnet-5-6, the schema_enforcement_failed stop reason, and thinking titles (beta)
* **api:** add resource-named ID fields to more delete responses and deprecate `id`
* **api:** add support for Academy enrollments
* **api:** add the cmek_not_approved error code to message creation
* **api:** remove the endpoint that deletes Admin API keys


### Bug Fixes

* **client:** send every `client.Get`, `client.Post` and `client.Execute` request to Bedrock, Vertex and AWS


### Chores

* **internal:** reword two tests of the Foundry and Bedrock Mantle clients


### Documentation

* **api:** note that adjacent AI research can trigger frontier_llm refusals
* **api:** say which credentials can read a compliance review item
* **api:** update the frontier_llm refusal category description

## [2.25.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.24.0...v2.25.0) (2026-12-18)

### Features

* **api:** add Claude Science to the product filter of the usage and cost reports
* **api:** add connector file upload and download counts to user analytics
* **api:** add each user's tagged request count to the analytics users report
* **api:** add images in MCP tool results

  Send `mcp-client-2026-11-21` in place of earlier MCP beta headers. In the beta types, the items of `mcp_tool_result` content are now text or image blocks, so code that assumes text needs to check each item's type.

* **api:** add none to Workspace safeguards_storage for zero data retention
* **api:** add organization_mcp_servers_disabled and organization_media_urls_disabled error codes
* **api:** add resource-named ID fields to Claude Tag delete responses and deprecate `id`
* **api:** add the schema_compilation_rate_limit_exceeded error code
* **vertex:** add vertex.NewClient for smaller binaries


### Bug Fixes

* **api:** declare organization_mcp_servers_disabled and organization_media_urls_disabled as 403 errors
* **client:** use HTTP/2 when http.DefaultTransport is a bare transport
* **tools:** keep the agent toolset's file tools in their directories while symlinks change

  `read`, `write`, `edit`, `glob` and `grep` now refuse a path through an absolute symlink. Relative symlinks that stay inside `Workdir`, or inside one of `AllowedRoots`, still work. Names with control or text-direction characters or invalid UTF-8 are refused, and `glob` and the built-in `grep` leave them out.

* **tools:** keep the memory sync inside its folders

  A symlink in the workdir can no longer lead the sync out of it. Memory files with a backslash in their name now sync, and ones with control or text-direction characters or invalid UTF-8 no longer do. A write to a memory file keeps its mode.

* **tools:** refuse a skill archive with an unsafe path

  An archive with `..`, a control or text-direction character or invalid UTF-8 in a path, or with the same path twice, is no longer installed at all, and only zip archives are. A `skills` directory that is an absolute symlink, or one that leads out of `Workdir`, is refused. A skill's files are now owner-only.

* **tools:** run ripgrep in the grep tool with a time limit and without the process's environment

  `rg` is stopped after 60 seconds. It gets only the locale, `TZ` and `TMPDIR` from the environment.


### Chores

* **api:** deprecate five webhook event types that are never sent
* **api:** remove deprecated beta header values

  Delete `message-batches-2024-09-24`, `prompt-caching-2024-07-31`, `pdfs-2024-09-25`, `token-counting-2024-11-01`, `token-efficient-tools-2025-02-19`, `extended-cache-ttl-2025-04-11`, `cache-diagnosis-2026-04-07` and `ce-user-management-2026-07-13` from your requests. `files-api-2025-04-14` and `skills-2025-10-02` select the beta response shapes, so pass them as strings until you have followed the [Files API](https://platform.claude.com/docs/en/build-with-claude/files#migrate-from-files-api-2025-04-14) and [Skills](https://platform.claude.com/docs/en/build-with-claude/skills-guide#migrate-from-skills-2025-10-02) migration guides.

* **docs:** clarify sandbox, skill and S3 descriptions on Amazon Bedrock
* **docs:** reword the transcripts_storage_required error description
* **internal:** add file system and process modules
* **internal:** keep edits to MCP tool results in ToParam
* **internal:** move boilerplate to separate files
* **internal:** move token counting on the Bedrock client into its own functions
* **internal:** remove unreleased code
* **internal:** use newer TLS and SSH settings in the dev container


### Documentation

* **api:** attaching safeguards storage turns retention on with zero data retention


### Refactors

* **credentials:** read credential and config files through the internal file system module

  A profile name may now contain any character that a file name may, such as a space. A credentials file may now be a symlink to a file that only its owner can access, and a write replaces the symlink. A credentials file is now refused if it belongs to another user who is not root, and a config file if other users can change it.

* **tools:** run the bash tool through the internal process module

  When the shell is stopped, jobs in a process group or session of their own are stopped too. Control characters such as `\r` are removed from the output, and at most 8 MiB of each of stdout and stderr is kept. Empty and relative entries of `PATH` and of variables such as `LD_LIBRARY_PATH` are dropped.

## [2.24.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.23.0...v2.24.0) (2026-12-16)

### Features

* **api:** add support for telemetry destinations outside beta
* **api:** remove deprecated fields from beta telemetry destinations

  The beta telemetry destinations resource no longer sends a beta value by default and has the same fields as the generally available API.

  Read `last_error`, `last_error_at` and `last_success_at` under `delivery_health.traces` instead of directly under `delivery_health`. The API's response to a delete has `telemetry_destination_id` instead of `id`.


### Bug Fixes

* **bedrock:** sign each request with the secret that the credentials provider returned for it

  This affects Bedrock and AWS clients whose credentials provider returns different keys for different requests, such as one client that serves several customers.

* **client:** keep every anthropic-beta value when signed in with a login or workload identity federation


### Chores

* **docs:** use us-east-1 in the External Storage region examples

## [2.23.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.22.0...v2.23.0) (2026-12-16)

### Features

* **api:** add IAM user and root user caller types for Amazon Bedrock
* **api:** add plugin IDs to organization plugin analytics
* **aws:** add AWSCredentials to aws.ClientConfig, to sign with AWS credentials you have already loaded
* **bedrock:** support token counting on the Bedrock client

  `Messages.CountTokens` and `Beta.Messages.CountTokens` now work on a client built with `bedrock.WithConfig` or `bedrock.WithLoadDefaultConfig`. They call Amazon Bedrock's [CountTokens](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_CountTokens.html) API.

  - AWS asks for the `bedrock:CountTokens` and `bedrock:InvokeModel` IAM permissions.
  - Bedrock counts tokens for some models only, by foundation model ID. For any other model, and for a `us.` inference profile ID, it answers 400.
  - Token counting requests leave the user profile ID out.


### Bug Fixes

* **api:** hide a webhook's new URL in debug output
* **client:** correct the token usage reported for server-side and streamed fallbacks, including on OpenTelemetry spans


### Performance Improvements

* **client:** cut the SDK's binary size overhead by 59% in basic programs


### Chores

* **docs:** clarify when Compliance Access Keys are accepted
* **docs:** describe plugin retry codes, scan findings and rate limits
* **docs:** name flat fees as a case where the Analytics API model field is null
* **docs:** update field descriptions for Amazon Bedrock
* **internal:** add a middleware that runs once around the retries
* **internal:** generate the AWS, Google Cloud and Foundry clients
* **internal:** generate the Vertex client
* **internal:** update code owners
* **internal:** wait longer for retries in a session tool runner property test


### Documentation

* **api:** clarify compaction block descriptions

## [2.22.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.21.0...v2.22.0) (2026-12-14)

### Features

* **api:** add `skill_id`, `message_batch_id` and similar fields to delete responses and deprecate their `id`
* **api:** add allow_on_chats_and_sessions to Project tag keys
* **api:** add chat and session tags to the usage and cost reports
* **api:** add Claude Meetings to the product filter of the usage and cost reports
* **api:** add named resource IDs such as session_id to webhook event data and deprecate data.id
* **api:** add read-only repositories to Claude Tag Bundles
* **api:** add support for plugins and plugin marketplaces outside beta

  The beta plugins methods and commands no longer send the
  ce-plugins-2026-09-01 beta header, which the API no longer needs.

  In the SDK libraries, for beta callers: the errors and details types for
  plugin_name_taken, registration_pending, scan_failed, scan_pending,
  skill_name_taken and unsupported_charset lose their Beta prefix and move out of
  the beta namespace. Plugin types that were nested under each use are now shared
  named types. An installation setting's target no longer has an
  organization_member variant. Names for the gitlab
  marketplace source and the cli component type now follow each language's
  spelling of GitLab and CLI.

  content_scan.reason is now an enum, and its values change from kebab-case to
  snake_case: credential-exposure becomes credential_exposure. Code that
  compares the old strings stops matching, with no error.

  In the SDK libraries and the CLI, the beta method and command that write a
  plugin's installation setting are renamed from set to update, the name they
  have outside beta.

  Names with the word sha now follow each language's spelling of SHA: commit_sha
  and last_sync_read_sha on plugin marketplaces, and sha on the beta Managed
  Agents commit checkout.

* **api:** add telemetry_destination_id to the telemetry destination delete response and deprecate id
* **api:** add the mcp_server_name_invalid error code
* **api:** filter the API key list by type and principal, list Admin API keys, and add `key_type`
* **api:** read, update and delete Admin API keys
* **api:** report automatic approvals of spend-limit increases
* **client:** add the refusal category to OpenTelemetry spans


### Bug Fixes

* **api:** document the storage_quota_exceeded error on Skills uploads
* **client:** don't retry a deployment's run when it may have started
* **client:** encode extra JSON fields in a stable order
* **client:** encode json.Number values as numbers instead of strings
* **client:** keep tool result content of an unknown type in ToParam
* **client:** keep unknown fields when converting content blocks with ToParam


### Performance Improvements

* **client:** decode response objects with fewer allocations


### Chores

* **api:** deprecate three delivery_health fields on telemetry destinations
* **docs:** clarify when thinking deltas include estimated_tokens
* **internal:** change how the dev container sets TLS for Node.js
* **internal:** fix embedded struct encoding and tests on 32-bit platforms
* **internal:** generate the Bedrock clients
* **internal:** keep sq out of the dev container
* **internal:** use newer TLS settings in the dev container

## [2.21.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.20.0...v2.21.0) (2026-12-10)

### Features

* **api:** add claude.ai Project filtering and grouping to the usage and cost reports
* **api:** add delivery_health.traces to beta telemetry destinations
* **api:** add Project tag filtering and grouping to the usage and cost reports
* **api:** add support for Project tags in the Admin API


### Bug Fixes

* **client:** don't retry tunnel or webhook creates that may have worked

  Creating a tunnel or an organization webhook is now retried only after a 429 or when no connection could be made. After a timeout, a dropped connection or a 5xx error, the object may exist, so check before you create it again.

* **client:** end a stream that stops receiving data

  A stream that receives no data for 5 minutes now fails with an error that wraps `context.DeadlineExceeded`. To change the limit, use `option.WithStreamIdleTimeout`. Pass 0 for no limit.

* **client:** keep an error's status when its body is cut off

  An API error whose body was cut off by a dropped connection returned the error of reading it, and could be retried whatever its status. It now returns an `*anthropic.Error` with its status, and is retried as that status says.

* **client:** keep first-party credentials off requests to other platforms
* **client:** record the created resource's ID on spans for union responses


### Chores

* **docs:** clarify plugin usage and unified chat counts in analytics
* **docs:** correct the descriptions of plugin warnings and `reach`

  A warning in a marketplace validation report can be a note that leaves nothing out of the plugin. The descriptions no longer say that every warning is something left out.

  A shell command marked with `!` in the text of a plugin's skills or commands can make the plugin's `reach` `privileged`. The description of `reach` now says so.

* **docs:** simplify descriptions of analytics counts
* **docs:** state the 456-day limit on how far back usage reports can start
* **internal:** fix a test that fails at random
* **internal:** support per-branch baselines in breaking change detection
* **internal:** tell reviewers how public names are cased


### Documentation

* **api:** clarify when linked_billing_required is returned

## [2.20.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.19.0...v2.20.0) (2026-12-09)

### Features

* **api:** add async tools and Managed Agents custom tool policies

  Adds `status` on tool results, the `wait_20261101` tool and `capabilities.async_tools`. Managed Agents gains `async_tools` on sessions and deployments, and `permission_policy` on custom tools.

* **api:** add Claude Tag Bundle repositories and plugins endpoints
* **api:** add compliance_api_in_use error for compliance settings updates
* **api:** add Connectors, Connector Requests and Connector Request Blocks to the Admin API
* **api:** add cryptanalysis refusal category
* **api:** add error codes for JSON value and document text limits
* **api:** add session error types for images and documents that an agent went on without
* **api:** add support for reading and replacing the IP allowlist
* **api:** add the baa_confirmation_required error to workspace create and update
* **api:** add the inference_geo_required error code to messages
* **api:** add the linked_billing_required error code
* **api:** add the media_download_failed and media_processing_failed error codes
* **api:** name the compliance review case action refusal
* **aws:** add Organization to aws.Client
* **config:** add AccountUUID to Credentials


### Bug Fixes

* **auth:** keep unknown credentials file fields on token refresh
* **client:** decode only the first value of a JSON body
* **client:** use the last value when a JSON object repeats a key
* **google-cloud:** send compliance routes to the organization endpoint
* **threads:** keep threading when `thread_not_found` follows a change to the request


### Chores

* **api:** remove retired Claude Mythos Preview model
* **docs:** add deprecation messages to deprecated fields
* **docs:** clarify what the Analytics file count includes
* **docs:** clarify when a plugin's skill name is already taken
* **docs:** drop workspace removal advice from telemetry destinations
* **docs:** say that Managed Agents keeps queued messages after an error


### Documentation

* **api:** list the supported order_by values for the analytics endpoints
* **api:** name the action that a compliance review case records
* **api:** say what to check when storage_not_ready lasts
* name the current permission for detaching External Storage

## [2.19.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.18.0...v2.19.0) (2026-12-07)

### Features

* **api:** add plugin_id to organization skills analytics
* **api:** add policy attestations and eligibility lists to beta user profiles

  The beta user profiles resource no longer sends a beta value by default and has the same fields as the generally available resource, plus policy_attestations. It keeps the enrollment URL method.

  Added: policy_attestations, eligibility list methods (list, retrieve, download), programs, enforcement_status, enforcement_actions and a filter on enforcement status when listing.

  Removed: trust_grants and its type, external_id and external_user_onboarded_at. Use programs, external_user_details.reference_id and external_user_details.onboarded_at.

  To read or write policy_attestations, pass the beta value platform-efs-attestation-2026-11-05. Each value is an object, or null to withdraw it. The eligibility list methods send that beta value themselves. Passing user-profiles-2026-08-18 or user-profiles-2026-09-04 returns that older format, which these types do not describe.

* **api:** add storage_capacity_reached error code on workspaces
* **api:** add typed errors for the eligibility list methods
* **api:** add user_profile_ids filter to list workspaces


### Bug Fixes

* **auth:** keep the login's scope and account details on token refresh
* **betafallback:** fold compaction_delta into the replayed compaction block
* **client:** hide sensitive values when a struct is printed

  A field that the API marks as sensitive now prints as `REDACTED` with `fmt` and with `slog`'s text handler. Read the field to get its value.

* **client:** ignore a "-" key when decoding params
* **client:** keep header params out of other calls that reuse options

  When calls shared an options slice with spare capacity, a header param of one call, such as `UserProfileID`, could be sent with another.

* **environments:** check memory files whose path is spelled another way

  Some disks find a file under several spellings of its name. The macOS default ignores letter case, for example. In the environment worker, a `write` to `NOTE.md` on such a disk now updates the memory `note.md`, and a `write` or `edit` that spells the path of a memory folder in another way fails. On any disk, a `write` or `edit` outside the memory folders fails while one of these folders cannot be looked up.

* **environments:** fail a `write` or `edit` that the memory store does not save

  In the environment worker, a `write` or `edit` of a memory file now uploads the content first. If the store refuses it, another session changed the memory, or the store does not confirm the upload within 30 seconds, the call returns an error with the reason. The content is then not written to the file. After a conflict, the worker downloads the other session's version. If the store saved an upload that it did not confirm, the next sync downloads it.

  The call also fails for the store's `.anthropic-memory-store` file, a path with a backslash, a folder that lost that file, and an `edit` of a file that is not valid UTF-8. A memory whose name is another spelling of `.anthropic-memory-store` no longer syncs.

  After the first download, each try of a background sync request now times out after 30 seconds, whatever the client's request timeout is.

* **environments:** report memory files that are not saved after `bash`

  After a `bash` command, the environment worker uploads the memory files that changed and waits at most 5 seconds for that. The result of the call then ends with a list of the memory files that are not saved, with the reason for each. A file is listed again only if it or its reason changes.

* **pagination:** auto-paging continues past an empty page while last_id is set
* **tools:** protect read-only directories from paths with another spelling

  On a disk that finds a file under several spellings of its name, as the macOS default does with letter case, `write` and `edit` could change a file in one of the `ReadOnlyRoots` through another spelling of its path. They now return an error. They also return an error when they cannot check whether a path is in one of these directories, for example because the directory cannot be looked up.

* **tools:** return images and PDFs from the agent toolset read tool as content blocks

  The `read` tool used to return them as garbled text. `MaxImageBase64Bytes` (5 MiB by default) and `MaxPDFBytes` (20 MiB by default) are new options on `AgentToolContext` that cap their size. `read` takes the media type from the file's first bytes, so a text file named `.png` is still read as text.

  `read` now refuses a file that isn't valid UTF-8 text. With `view_range` it still returns the valid lines of such a file.


### Performance Improvements

* **client:** decode deeply nested JSON values faster


### Chores

* **docs:** clarify that a service account's roles limit its org:admin token
* **docs:** clarify when a user profile can be deleted
* **docs:** correct the availability note on the project usage endpoint
* **docs:** reword Claude Code managed settings descriptions
* **docs:** update telemetry destination descriptions
* **internal:** use Debian 13 in the dev container
* **tests:** use the API examples' values for maps of any values in generated tests


### Documentation

* **api:** say which user a compliance review item's actor names
* include the descriptions of union types

## [2.18.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.17.0...v2.18.0) (2026-12-03)

### Features

* **api:** add the beta analytics list of projects in the new projects experience
* **api:** add the organization_url_fetch_disabled error code


### Bug Fixes

* **client:** keep a base URL's password out of the URL parse error
* **client:** name the host, not the URL, when a connection fails

  The returned error now wraps the `*url.Error`, so the type assertion `err.(*url.Error)` no longer matches. `errors.As`, `errors.Is` and `err.(net.Error)` work as before.

* **client:** return the network error when a JSONL stream drops mid-line

  `Err()` on a JSONL stream, such as the results of a Message Batch, returned a JSON syntax error when the connection dropped in the middle of a line. It now returns the error of the failed read, such as `io.ErrUnexpectedEOF`. A last line that the drop left without its newline is no longer yielded.

* **client:** use the API's error message, not the whole response body, as the error message
* **config:** keep a base URL's password out of the token endpoint error
* **tools:** give the model the API error's own message when a tool result is refused

  When the API refuses a tool's result with a 400 or a 413, the session tool runner's error result is now `The API refused the result of tool '<name>': ` followed by the error's `Error()` text. It was the status and `error.message`, or the status's standard text.

* **tools:** refuse a `replace_all` edit whose result is over the file size limit

  This applies to a `replace_all` edit of two or more matches. The limit is `MaxFileBytes`, 256 KiB by default, and the file is left unchanged.


### Performance Improvements

* **client:** cache struct field lookups when decoding responses
* **client:** speed up decoding of response objects
* **streaming:** return a one-block session preview's text without copying it
* **tools:** read only tool and status events from a session's history


### Chores

* **docs:** clarify what a federation rule's match must contain
* **docs:** update example request bodies
* **docs:** use example.com in example email addresses
* **internal:** add this repository's review rules
* **internal:** rename the message thread helper's files


### Documentation

* **api:** clarify that max_tokens applies to each model call
* **api:** clarify when SCIM-provisioned RBAC groups can be changed
* **api:** say to retry storage_not_ready in a minute

## [2.17.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.16.0...v2.17.0) (2026-12-01)

### Features

* **api:** add support for Claude Managed Agents on Amazon Bedrock
* **api:** add the storage_not_ready error code
* **tools:** add `MaxConcurrentCalls` to the session tool runner and the environment worker

  With a value above 1, or a negative value for no limit, the calls of different session threads run concurrently. Calls still run one at a time by default.


### Bug Fixes

* **api:** drop the stray "s" from beta union fields of Params types

  A beta union field whose name comes from a type name with `Params` in it kept the "s" of `Params`. These fields, and the constructor functions named after them, lose it. `MessageCreateParamsContainerUnion` keeps `OfContainers`.

  | Union type | Old field | New field |
  | --- | --- | --- |
  | `BetaManagedAgentsModelConfigParamsEffortUnion` | `OfBetaManagedAgentsModelConfigsEffortBetaManagedAgentsEffortLevel` | `OfBetaManagedAgentsModelConfigEffortBetaManagedAgentsEffortLevel` |
  | `BetaManagedAgentsMultiagentPredefinedAgentParamsUnion` | `OfBetaManagedAgentsAgents` | `OfBetaManagedAgentsAgent` |
  | `BetaManagedAgentsMultiagentPredefinedAgentParamsUnion` | `OfBetaManagedAgentsMultiagentSelfs` | `OfBetaManagedAgentsMultiagentSelf` |
  | `BetaDeploymentNewParamsAgentUnion` | `OfBetaManagedAgentsAgents` | `OfBetaManagedAgentsAgent` |
  | `BetaDeploymentUpdateParamsAgentUnion` | `OfBetaManagedAgentsAgents` | `OfBetaManagedAgentsAgent` |
  | `BetaMessageNewParamsContainerUnion` | `OfContainers` | `OfContainer` |
  | `BetaMessageBatchNewParamsRequestParamsContainerUnion` | `OfContainers` | `OfContainer` |
  | `BetaManagedAgentsMultiagentRosterEntryParamsUnion` | `OfBetaManagedAgentsAgents` | `OfBetaManagedAgentsAgent` |
  | `BetaManagedAgentsMultiagentRosterEntryParamsUnion` | `OfBetaManagedAgentsMultiagentSelfs` | `OfBetaManagedAgentsMultiagentSelf` |
  | `BetaManagedAgentsMultiagentRosterEntryParamsUnion` | `OfBetaManagedAgentsAdvisors` | `OfBetaManagedAgentsAdvisor` |
  | `BetaSessionNewParamsAgentUnion` | `OfBetaManagedAgentsAgents` | `OfBetaManagedAgentsAgent` |
  | `BetaSessionNewParamsAgentUnion` | `OfBetaManagedAgentsAgentWithOverridess` | `OfBetaManagedAgentsAgentWithOverrides` |

  | Old function | New function |
  | --- | --- |
  | `BetaManagedAgentsMultiagentPredefinedAgentParamsOfBetaManagedAgentsAgents` | `BetaManagedAgentsMultiagentPredefinedAgentParamsOfBetaManagedAgentsAgent` |
  | `BetaManagedAgentsMultiagentRosterEntryParamsOfBetaManagedAgentsAgents` | `BetaManagedAgentsMultiagentRosterEntryParamsOfBetaManagedAgentsAgent` |
  | `BetaManagedAgentsMultiagentRosterEntryParamsOfBetaManagedAgentsAdvisors` | `BetaManagedAgentsMultiagentRosterEntryParamsOfBetaManagedAgentsAdvisor` |

* **environments:** claim a work item before serving it and do not stop items whose lease was lost

  - The poller's `AutoStop` now sends a force stop.
  - `HandleItem` logs a failure instead of returning it if the lease was lost.
  - Memory files are also uploaded when the session goes idle, and the skills of subagents are downloaded too. Of two skills with one name, the first is kept (was the last).

* **tools:** kill what the `bash` tool's shell started, and save long output to a file

  - A timeout or a cancellation kills the shell and its background jobs. Once a shell has ended, `bash` refuses calls until one passes `restart`.
  - A command may run for 295 seconds (was 120). Output is stdout and then stderr (stderr first for a failed command), cut after 30,000 characters (was the last 100 KiB), with the path of a file that has the rest.
  - `read` asks for a `view_range` above 110,000 bytes (was 256 KiB).
  - The shell has no terminal, and errors no longer end with the exit code.

* **tools:** run only the session tool calls that the session is waiting on

  - The context of a running tool is cancelled when the session no longer accepts its result or the runner stops. The default `ToolTimeout` is 325 seconds (was 120).
  - `bash` keeps one shell for each session thread.
  - A permanent API error from reading the session, such as the 404 for a deleted session, is returned from `Err`.

* **tools:** wait at most 150 seconds for a cancelled tool when the session tool runner stops

## [2.16.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.15.0...v2.16.0) (2026-11-30)

### Features

* **api:** add api_key_requester_unconfirmed error code to the Admin API
* **api:** add error codes for cost report size limits
* **api:** add the user_profile_cleared error code to workspace updates


### Bug Fixes

* **client:** refuse the Admin API on Vertex and Bedrock with a clear error
* **client:** show the method, host and path that were sent in API errors

  An error from a client whose middleware changes the URL, such as the Bedrock and Vertex clients, used to show the URL from before that change.


### Chores

* **api:** remove retired Claude Sonnet 4.5 models
* **docs:** clarify which speed needs the fast mode beta header
* **docs:** explain the compliance review policy category values

## [2.15.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.14.0...v2.15.0) (2026-11-24)

### Features

* **api:** add Google-managed data controls for Google Cloud projects
* **api:** add Google-managed data controls for user profiles
* **api:** add support for compliance review cases, notices, and items


### Bug Fixes

* **client:** send fractional seconds in date-time params


### Chores

* **docs:** name both causes of the tool use limit error
* **docs:** update example workspace and API key IDs

## [2.14.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.13.0...v2.14.0) (2026-11-23)

### Features

* **api:** add an error code to Message Batches creation
* **api:** add External Storage to the Admin API beta
* **api:** add webhook events for external storage failure and recovery


### Bug Fixes

* **api:** change the type of ErrorDetailsUnion.Field to string

  To compare it with a `WorkspacePolicyField` value, use `AsWorkspacePolicyViolation().Field`. The beta methods `Workspaces.Get`, `Workspaces.Archive` and `ComplianceSettings.Get` now take a params argument.

* **client:** don't retry a message batch create that may have succeeded

  Creating a message batch is now retried only after a 429 or when no connection could be made. After a timeout, a dropped connection or a 5xx error such as 529, the call returns the error. List your batches before you send it again.


### Chores

* **api:** mark Claude Opus 4.5 as deprecated (end-of-life January 22, 2027)
* **docs:** clarify when plugin archive downloads are recorded and who gave a share
* **docs:** correct organization-type notes in usage and cost reports
* **docs:** describe the user profile endpoints and link to the guide
* **docs:** use realistic example values in more request bodies


### Documentation

* **api:** shorten the human_review description

## [2.13.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.12.0...v2.13.0) (2026-11-20)

### Features

* **api:** add the image_dimensions_too_large error code


### Bug Fixes

* **bedrock:** send the user profile ID in the request body

  Amazon Bedrock reads `user_profile_id` from the request body and ignores the `anthropic-user-profile-id` header, so a profile ID given to a client made with `bedrock.WithConfig` or `bedrock.WithLoadDefaultConfig` was not applied. The client now moves it into the body of Messages requests and no longer sends the header. A `user_profile_id` already in the body takes priority over the header.

  Some models on Bedrock do not support user profiles. A request to one of them with a profile ID now fails with a 400 error; before, the ID was ignored. Leave the ID off requests to those models.


### Chores

* **docs:** clarify billing_policy in batches and two billing errors

## [2.12.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.11.0...v2.12.0) (2026-11-19)

### Features

* **api:** add Claude Code managed settings to the Admin API
* **api:** add the sandbox_egress_restricted error to Admin API plugin methods


### Bug Fixes

* **client:** treat an empty ANTHROPIC_BASE_URL as unset


### Chores

* **docs:** explain how the input-token rate limit types differ
* **docs:** name Claude Security in the usage and cost report descriptions
* **docs:** note that a Google Cloud external key's provider and key_name can't be changed

## [2.11.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.10.0...v2.11.0) (2026-11-17)

### Features

* **api:** add beta support for the billing_policy request parameter
* **api:** add contract_spend_limit_reached error code to messages
* **api:** add error codes for linked billing refusals
* **api:** add the user_profile_billing_not_authorized error code
* **api:** add webhook events for external key failure and recovery


### Bug Fixes

* **environments:** stop EnvironmentWorker from running tools for a terminated session

  For a terminated session, which includes an archived one, the worker now force-stops the work item right after it retrieves the session, before it downloads skills or memory stores. `HandleItem` no longer returns `ErrSessionMemoryNoToken` or a `SessionMemoryError` for such a session.

* **sessions:** keep the session tool runner's MaxIdle countdown running when a session thread terminates

  If the runner fails to read the session's event history after a reconnect, a termination that then arrives on the event stream still cancels the countdown, until the next idle or successful read.

* **sessions:** stop the session tool runner from running the tool calls of a terminated session thread

  Once a `session.thread_status_terminated` event names a child session thread, the runner also no longer yields that thread's calls, including a denied call (`Confirmation="deny"`) and a call to a tool that it does not own. It no longer waits for a confirmation of any of that thread's calls either. If a tool is already running for one of the thread's calls when the session thread terminates, the runner cancels the tool's context, still yields the call with `Posted=false` and posts no result.

* **sessions:** stop the session tool runner from waiting for the confirmation of an interrupted tool call when listing the session's events fails partway

  After such a failure, an interrupt no longer starts the `MaxIdle` countdown from an idle that came before the failure. The runner waits for the next idle.


### Chores

* **api:** rename error data models, deprecating the old names
* **docs:** clarify which AWS KMS keys a workspace can use on Claude Platform on AWS
* **docs:** clarify which credential work get, update and list accept
* **docs:** clarify which uploads a plugin pin holds back
* **docs:** note that a plugin scan's reason also covers errored scans

  `content_scan.reason` on an errored scan now says why there is no verdict. It is not a security finding, so code that treats any `reason` as a concern should also check `status`.


### Documentation

* name each SDK's own types in rename deprecations

## [2.10.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.9.0...v2.10.0) (2026-11-16)

### Features

* **api:** add source and error codes to the RBAC Role read endpoints
* **api:** add Update Bundle, which sets a Claude Tag Bundle's instructions, and return instructions on Bundle


### Bug Fixes

* **tools:** fully resolve file tool paths that pass through a dangling symlink
* **tools:** ignore ripgrep config files in the agent toolset's grep tool
* **tools:** look for a NUL byte before the grep tool's built-in search reads a whole file

  The built-in search of `grep` still skips a file with a NUL byte in its first 512 bytes, and now looks before it reads the rest. A file that reports a size of 0 but holds far more, such as `/proc/self/pagemap`, used to be read whole and could exhaust memory. `read`, `edit` and the built-in search now also apply their size limit to the bytes a file yields, not only to the size it reports.

* **tools:** make agent toolset files and directories owner-only

  The `write` tool now creates files as `0600` and directories as `0700` (they were `0644` and `0755`), and a downloaded skill's directory is `0700`. A process that runs as another user, such as a sidecar or a web server, can no longer read them. A file that `write` or `edit` replaces now keeps its permission bits, where before it was reset to `0644`. To share a file with another user, create it with the permissions you want before the agent writes to it, or run `chmod` afterwards.

* **tools:** pass over an rg inside the directories the agent toolset's file tools can write

  `grep` passes over an `rg` that resolves to somewhere inside `Workdir` or `AllowedRoots`, whatever the letter case or Unicode form. It uses the next `rg` on `PATH`, or the built-in search when there is none. On Windows only `rg.exe` is used, and an `rg.cmd` or `rg.bat` wrapper is passed over. With a `Workdir` that holds every `rg` on the host, such as `/`, every search is a built-in search. `rg` no longer gets the `ANTHROPIC_*` variables of the process, like the shell of `bash`, and both now drop them whatever the letter case of the name.


### Performance Improvements

* **client:** speed up JSON decoding of request param types


### Chores

* **api:** deprecate old beta header values

  The API still accepts these values, but a later release removes them from the SDKs. Delete `prompt-caching-2024-07-31`, `pdfs-2024-09-25`, `token-counting-2024-11-01`, `token-efficient-tools-2025-02-19`, `extended-cache-ttl-2025-04-11`, `cache-diagnosis-2026-04-07` and `ce-user-management-2026-07-13` from your requests. `files-api-2025-04-14` and `skills-2025-10-02` select the beta response shapes, so follow the Files API and Skills migration guides before you delete them.

  In C#, the `AnthropicBeta` enum's members have new numbers, so code compiled against an earlier SDK version sends a different beta value, with no error, until you rebuild it.

* **api:** stop sending an old beta header on batch requests

  `beta.messages.batches` no longer sends `message-batches-2024-09-24`, which the API doesn't need. If your client sets a default `anthropic-beta` header, these requests now send it, where in some SDKs the old value replaced it. The API still accepts the old value. If you set it yourself, delete it: a later release removes it from the SDKs.

* **docs:** add an example value for the workspace name
* **docs:** clarify when the auto permission policy denies a tool call
* **docs:** clarify which workspaces an external key can be attached to
* **docs:** recommend multiagent_20261001 over the coordinator type
* **docs:** say when organization_id is required on plugin reads

## [2.9.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.8.0...v2.9.0) (2026-11-10)

### Features

* **api:** add Claude Tag metrics to the analytics summaries and users reports
* **api:** add reply_mode to Claude Tag Slack channel settings


### Bug Fixes

* **bedrock:** return an error when the model is empty, "." or "..", and fully escape a model that contains a space, so neither can send the request to a different URL. The model ID's ":" is now sent as it is in the request path rather than as "%3A"; Amazon Bedrock accepts both. The characters ! $ & ' ( ) * + , ; = @ are no longer percent-encoded either, as in other path parameters
* **client:** in the bedrock, vertex and googlecloud packages, return an error for a model, project, region, location or workspace ID that has nothing, "." or ".." before its first ";", such as ";x", ".;x" or "..;x", because some servers drop the ";" and what follows it and read what is left as an empty or dot segment. Only the routes that need a workspace ID return the error for a googlecloud workspace ID such as ";x". An empty region passed to vertex.WithCredentials, which was sent as "/locations//publishers", is now an error too, and vertex.WithGoogleAuth panics for a region such as ";x", as it does for an empty one
* **google-cloud:** percent-encode the project, location and workspace ID in the base URL, so a "/" in one no longer adds path segments, and return an error when one is "." or "..". The characters ! ' ( ) * in one are no longer percent-encoded, as in other path parameters
* **vertex:** percent-encode the project ID, region and model in the request path, so a "/" in one no longer adds path segments, and return an error when the project ID or region is "." or "..". The characters ! ' ( ) * in the project ID or region are no longer percent-encoded, as in other path parameters
* **vertex:** return an error when the model of a Messages request is empty, null or missing, instead of sending the request to ".../publishers/anthropic/models/:rawPredict"


### Chores

* **docs:** clarify display_name for RBAC Roles created by Anthropic
* **docs:** clarify plugin delete and skill name conflict descriptions
* **docs:** clarify when to omit user_profile_id on external keys
* **docs:** note that Claude Tag settings accept self-hosted runner pools
* **docs:** update model descriptions


### Documentation

* **examples:** show multiagent when creating a Managed Agents agent

## [2.8.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.7.0...v2.8.0) (2026-11-09)

### Features

* **api:** accept user_profile.program_status_updated on organization webhook endpoints
* **api:** add claude-fable-5-2 and claude-mythos-5-2
* **api:** add parent organization filtering and grouping to the usage and cost reports
* **api:** add the sandbox_egress_restricted error to Admin API write methods
* **api:** add the user_profile.program_status_updated webhook event


### Bug Fixes

* **streaming:** drop the trailing newline from stream error messages
* **tools:** keep bash tool commands out of the shell history file
* **tools:** keep server tools passed in params when using the beta tool runner
* **tools:** run bash tool commands containing ! or tabs as written


### Chores

* **api:** remove some error detail types and update descriptions
* **docs:** say when a work heartbeat does not compare its value
* **docs:** update model descriptions
* **internal:** generate the stream error decoder


### Documentation

* **client:** list error code types in api.md
* **examples:** print every text block in the reply
* show lists in doc comments as lists

## [2.7.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.6.0...v2.7.0) (2026-11-05)

### Features

* **api:** add error code for ramp limit errors
* **api:** add error codes for External Key validation failures
* **api:** add support for signing organization members out everywhere


### Bug Fixes

* **client:** don't repeat creates when a retry could duplicate them
* **client:** don't repeat RBAC group creates a retry could duplicate
* **client:** stop panicking when a hand-built Error is printed


### Chores

* **docs:** describe the type and message of API errors
* **internal:** tell contributors when a runtime type check belongs
* **tests:** ignore an ambient ANTHROPIC_BASE_URL in the auth and tool runner tests


### Documentation

* **client:** describe the type, message, code and details of API errors
* **client:** list each method's errors without their descriptions

## [2.6.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.5.0...v2.6.0) (2026-11-04)

### Features

* **api:** add error details types and new error type values
* **api:** add ids filter to list workspaces
* **client:** add ErrorCode constants, and Message, ErrorCode and Details on Error


### Bug Fixes

* **api:** capitalize CMEK in error details type names
* **api:** move some error details types to the resource they describe
* **client:** refuse a path parameter that is empty, . or .. before a ;
* **client:** send ! ' ( ) * , ; unescaped in path parameters


### Chores

* **api:** update example values for pattern-constrained string fields
* **client:** make ErrorCode a method on Error
* **docs:** clarify plugin reach values
* **docs:** clarify plugin version description and plugin reach
* **docs:** clarify plugin version description length
* **docs:** clarify some API field descriptions
* **docs:** clarify three error descriptions
* **docs:** clarify which blocks to send back around a fallback block
* **docs:** correct Claude Tag direct message notes in usage reports
* **docs:** reword Dream and RBAC role permission descriptions
* **docs:** update the telemetry destination headers description
* **docs:** use the Claude Platform name in analytics filter docs
* **internal:** accept changelog entry files in the changelog check
* **internal:** export ValidateRequestPath for use within the module
* **internal:** generate the OpenTelemetry span attribute reads


### Documentation

* **api:** show each field's own description for `speed`
* clean up escapes and code spans in doc comments
* keep links to pointer types in doc comments

## [2.5.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.4.0...v2.5.0) (2026-11-02)

### Features

* **api:** add GA methods for analytics, spend limits and RBAC
* **api:** add named beta types for unified metrics and RBAC delete responses
* **api:** add shared analytics order and increase request actor types
* **api:** add tool_use_limit_reached_error and compaction_limit_reached_error session error types
* **api:** add types for analytics group_by and spend limit period filters


### Bug Fixes

* **api:** require always-sent analytics fields and drop the unused project product field
* **sessions:** check evaluated_permission on every tool call the runner dispatches


### Chores

* **docs:** clarify the Slack channel id description
* **docs:** clarify what the capability_access_all role action grants
* **docs:** link Dreams model fields to the supported models section
* **internal:** add a section for each repository's own review rules
* **internal:** plainer wording in worker comments
* **internal:** stop encoder state leaking between marshal calls


### Documentation

* **readme:** point to the docs site for documentation
* add a description to the AnthropicBeta type

## [2.4.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.3.0...v2.4.0) (2026-10-26)

### Features

* **api:** add user_profile_id to External Keys and Workspaces


### Chores

* **ci:** remove unused build upload steps
* **docs:** clarify what disabling the Compliance API stops
* **docs:** update example user ID in Admin API examples
* **tests:** fail with a hint when the mock server is not running

### Documentation

* **examples:** use current model IDs
* link to the SDK documentation instead of removed README sections

## [2.3.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.2.0...v2.3.0) (2026-10-23)

### Features

* **api:** add Claude Tag endpoints for Claude Enterprise organizations
* **google-cloud:** add user profiles and send them to the organization endpoint


### Bug Fixes

* **auth:** don't overwrite a credentials file or spend its refresh token on a client's per-request base URL override


### Chores

* **client:** stop sending query params hardcoded in endpoint paths
* **docs:** improve the descriptions of the code execution tool and its encrypted results
* **docs:** reword work queue, skill and external key descriptions
* **docs:** update descriptions of the per-user usage and cost reports
* **internal:** carry endpoint path query params to the request layer
* **internal:** check the repository by owner and public name in workflows
* **internal:** read the beta route qualifier instead of the beta=true query
* **internal:** remove preview build upload from CI
* **internal:** stop expecting the beta query param in tests


### Documentation

* **client:** correct two doc comments on param.Opt
* **google-cloud:** update the product name
* update the README and the example request

## [2.2.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.1.0...v2.2.0) (2026-10-23)

### Features

* **api:** add support for message threads
* **api:** add usage and cost reports by dimension, mark older reports legacy


### Bug Fixes

* **auth:** don't share an in-flight token fetch across base URLs
* **tools:** send a change made in place to an earlier message of a tool runner with the next request


### Chores

* **docs:** clarify plugin content scan and validation descriptions
* **docs:** clarify plugin served_version_pinned and updated_at
* **docs:** fix usage and cost report examples and ending_at docs
* **docs:** rate limit model lists vary by organization and workspace

## [2.1.0](https://github.com/anthropics/anthropic-sdk-go/compare/v2.0.0...v2.1.0) (2026-10-21)

### Features

* **api:** add enforcement status, actions and filter to user profiles

## [2.0.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.84.0...v2.0.0) (2026-10-21)

### ⚠ BREAKING CHANGES

* **api:** add support for new API version 2026-10-21

### Features

* **api:** add a workspace_id filter and the usage_tier scope type to list spend limits
* **api:** add support for new API version 2026-10-21


### Chores

* require Go 1.25 or later


### Documentation

* **api:** remove outdated system role note from messages description

## [1.84.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.83.0...v1.84.0) (2026-10-20)

### Features

* **api:** add org webhook endpoints and user profile enforcement events


### Chores

* **ci:** run the changelog check on a standard runner

## [1.83.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.82.0...v1.83.0) (2026-10-20)

### Features

* **api:** add data_refreshed_at and has_more to analytics report pages
* **api:** add workspace rate-limit updates to the Admin API
* **api:** make User Profiles generally available
* **client:** yield server-sent events with unrecognized event names
* **google-cloud:** use the v1 endpoints and add the organization endpoint


### Bug Fixes

* **client:** close the response body of calls that discard the response
* **client:** treat x-amz-security-token as a sensitive header


### Chores

* **ci:** fix Go cache restore when go.mod sets a newer toolchain
* **ci:** skip the changelog check on draft pull requests
* **docs:** add credential expiry descriptions to the Managed Agents API reference
* **docs:** add Messages API request descriptions
* **docs:** correct plugin manifest_version and reach descriptions
* **docs:** improve Managed Agents memory store descriptions
* **docs:** improve Managed Agents vault and credential descriptions

## [1.82.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.81.0...v1.82.0) (2026-10-15)

### Features

* **api:** add between_tools to thinking types in model capabilities
* **api:** add the speed parameter and usage.speed to Messages
* **api:** return a Console organization's usage-tier spend cap as a read-only spend limit


### Chores

* **ci:** speed up breaking change detection
* **docs:** describe headers on Managed Agents and telemetry endpoints
* **tests:** add tests for custom HTTP clients and trace propagation


### Documentation

* **api:** note that some models need a beta header to use speed

## [1.81.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.80.0...v1.81.0) (2026-10-14)

### Features

* **api:** add execution_identity to Managed Agents agents
* **api:** add organization_type_not_supported error to spend limit lists
* **api:** add telemetry destination test endpoint
* **api:** add telemetry destinations to the Admin API
* **client:** add native support for OpenTelemetry tracing

  If your app registers a global tracer provider, the SDK will create spans with it after upgrading, and they'll be exported with the rest of your traces. Requests will also get trace context headers from the global propagator. To disable, pass `option.WithoutOpenTelemetry()` to the client or set `ANTHROPIC_OPEN_TELEMETRY=false`. Learn more in the [documentation](https://platform.claude.com/docs/en/manage-claude/opentelemetry/sdk).


### Bug Fixes

* **api:** rename telemetry destination test response model
* **client:** return a constant's value from a param union's getter
* **client:** skip comment-only blocks when decoding event streams
* **client:** treat proxy-authorization as a sensitive header
* **sessions:** settle tool calls invalidated by a processed session-wide interrupt
* set the required type field in union param constructor helpers


### Chores

* **docs:** correct prefill, thinking, fallback and model descriptions
* **docs:** document the scope required to assign the managed role
* **docs:** update model examples
* **internal:** narrow the tripwire test rule in the contributor guides
* **tests:** stop listing the stream event types in the accumulator test


### Documentation

* **api:** clarify when custom tool results can be sent
* **api:** say is_enabled is always true for user spend limits

## [1.80.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.79.1...v1.80.0) (2026-10-09)

### Features

* **api:** add types for the Chat and Cowork unified analytics metrics
* **api:** add workflows, multiagent configuration and thread status filtering to Managed Agents

## [1.79.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.79.0...v1.79.1) (2026-10-08)

### Chores

* **ci:** check that pull requests update the changelog
* **docs:** note that listing Claude Console spend limits is in early access

## 1.79.0 (2026-10-07)

Full Changelog: [v1.78.0...v1.79.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.78.0...v1.79.0)

### Features

* **api:** add claude-haiku-5-5 and typed computer and browser toolset tool calls ([1930a5e](https://github.com/anthropics/anthropic-sdk-go/commit/1930a5e29fccbdb6b779efcfba5d781a4ab924ff))
* **api:** add disabled to thinking types in model capabilities ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **api:** add display_name to RBAC roles and deprecate name ([e568369](https://github.com/anthropics/anthropic-sdk-go/commit/e56836904bdeaf4fc6c0a851b5116ae0a860d4f7))
* **api:** add include_default parameter to list workspaces ([a2acfc6](https://github.com/anthropics/anthropic-sdk-go/commit/a2acfc6881860c3d59a0114869e29605c6002994))
* **api:** add lifecycle stage fields and filter to /v1/models ([2b3ea06](https://github.com/anthropics/anthropic-sdk-go/commit/2b3ea06dcfa6da5736c91dd0fa559f80088e5762))
* **api:** add line to model objects ([24b1d56](https://github.com/anthropics/anthropic-sdk-go/commit/24b1d560f72c687b3fd352dba258684a04de179f))
* **api:** add url_sources to the Managed Agents web_fetch tool config ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **api:** add web search and code execution support to model capabilities ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **client:** add All() iterators to SSE streams and auto-pagers ([b0d7423](https://github.com/anthropics/anthropic-sdk-go/commit/b0d7423fb27d3b2d16f22fcf07be537674eaafb5))


### Bug Fixes

* **api:** send the beta header by default when listing spend limits ([b8bcfc7](https://github.com/anthropics/anthropic-sdk-go/commit/b8bcfc7acb7829b8507dabb930b37013c5c6c3e1))
* **auth:** require https or loopback at every token endpoint ([#431](https://github.com/anthropics/anthropic-sdk-go/issues/431)) ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **client:** percent-encode path params and reject dot-segment values ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **client:** return the field error when a param union variant fails to decode ([a59fef2](https://github.com/anthropics/anthropic-sdk-go/commit/a59fef29a2600210cf4f39a0728b3d326a335f92))
* **client:** send array header params as a single comma-separated header ([dace66e](https://github.com/anthropics/anthropic-sdk-go/commit/dace66efb2158e2f0370a4b10486c39738d223d0))
* **client:** send default and caller-provided array header values in a single header ([1ca109c](https://github.com/anthropics/anthropic-sdk-go/commit/1ca109ce1b566c1e44f10933dc82a96c11b55bad))
* **environments:** keep a local edit made after a memory upload whose response was lost ([#441](https://github.com/anthropics/anthropic-sdk-go/issues/441)) ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* return unmodeled content blocks and citations from ToParam instead of panicking ([#436](https://github.com/anthropics/anthropic-sdk-go/issues/436)) ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))


### Chores

* **api:** keep the MessageParam name and drop generated constructors ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **api:** mark the Text Completions API as deprecated ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **docs:** correct example groups in rate limit list description ([a489eb3](https://github.com/anthropics/anthropic-sdk-go/commit/a489eb335f25d9772ef997ba90fc9b7e013be86a))
* **docs:** correct when usage and cost report data becomes final ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **docs:** describe a federation rule's target by its type ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **docs:** fix example IDs in sessions, agents and vault credentials ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **docs:** update Managed Agents multiagent and thread descriptions ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **docs:** update the activity summaries endpoint description ([86f2da1](https://github.com/anthropics/anthropic-sdk-go/commit/86f2da1478166c2c22ccc096796163b84a7e2f4e))
* **docs:** update the description of the Model line field ([ad2ed3e](https://github.com/anthropics/anthropic-sdk-go/commit/ad2ed3e779b9a34708ce542ba54cd85b6078158f))
* **internal:** add REVIEW.md with review instructions ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **internal:** make mock server spec updates smaller in git history ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **internal:** move the custom unmarshaler test into the param decode tests ([#444](https://github.com/anthropics/anthropic-sdk-go/issues/444)) ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **tests:** run tests skipped for a query param bug that is now fixed ([3a8025b](https://github.com/anthropics/anthropic-sdk-go/commit/3a8025b96c0986ce25e79a9ff5a5168dc5140f34))
* **tests:** run tests that an older mock server could not serve ([4735a5a](https://github.com/anthropics/anthropic-sdk-go/commit/4735a5a6c013db34edb5b4cfe3eec18d3ae887f6))


### Documentation

* **api:** list streaming-only methods in api.md under their real names ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **api:** state the agent tools limit as 256 ([cfd31a5](https://github.com/anthropics/anthropic-sdk-go/commit/cfd31a50de92e15b98cb80060ea5c5e7c88479de))
* **beta:** point structured-output helper docs at output_config.format ([#429](https://github.com/anthropics/anthropic-sdk-go/issues/429)) ([3b88a46](https://github.com/anthropics/anthropic-sdk-go/commit/3b88a469dbe4f534ced7edd06029f25a2b884641))
* **client:** remove outdated param.Field note from Execute ([fce1d47](https://github.com/anthropics/anthropic-sdk-go/commit/fce1d47ed58870fd05a813de2c2a609397240b8a))

## 1.78.0 (2026-09-30)

Full Changelog: [v1.77.0...v1.78.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.77.0...v1.78.0)

### Features

* **api:** add list spend limits endpoint ([597ed95](https://github.com/anthropics/anthropic-sdk-go/commit/597ed951b374caed841d1e3ac20ae3974e9d4cad))


### Chores

* **api:** mark Claude Sonnet 4.5 as deprecated (end-of-life November 30, 2026) ([5464a3e](https://github.com/anthropics/anthropic-sdk-go/commit/5464a3e35b37cd5dfbded29d1d6c4b6e21d81928))

## 1.77.0 (2026-09-30)

Full Changelog: [v1.76.0...v1.77.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.76.0...v1.77.0)

### Features

* **analytics:** keep the per-user report actor a union ([#416](https://github.com/anthropics/anthropic-sdk-go/issues/416)) ([03b3feb](https://github.com/anthropics/anthropic-sdk-go/commit/03b3febaa33eb719a0d02fce1c4f188b4e7e5353))
* **api:** add a refusal stop reason and stop_details to Managed Agents session idle events ([2225664](https://github.com/anthropics/anthropic-sdk-go/commit/22256643c4c083be32f5d3e85923f08df78f1234))
* **api:** add Claude Enterprise analytics, spend limits, and RBAC groups and roles to the Admin API ([9039d31](https://github.com/anthropics/anthropic-sdk-go/commit/9039d31a7d3bb1d8b61e052f62415f754f829460))
* **api:** add per-user usage and cost reports to the Admin API analytics ([14fa777](https://github.com/anthropics/anthropic-sdk-go/commit/14fa7778260c0f4ecb7db05e82e0699b7e2b9366))
* **api:** add Plugins and Plugin Marketplaces to the Admin API ([785997a](https://github.com/anthropics/anthropic-sdk-go/commit/785997aca3d92c84d538b81f8454dd3147df90b5))
* **api:** add repository error types to Managed Agents session errors ([9dfb79b](https://github.com/anthropics/anthropic-sdk-go/commit/9dfb79bef0da35b98523b7e85235929294af2ac3))
* **api:** allow removing a plugin's org-wide installation setting ([ef365f2](https://github.com/anthropics/anthropic-sdk-go/commit/ef365f24760f2035187f360d42139cdb3420c452))
* **api:** MCP tunnels beta: add read-only `transport` object to Tunnel and return the one-time relay `token` in the create response ([f6572a5](https://github.com/anthropics/anthropic-sdk-go/commit/f6572a529dee57053b4f42ef07cc771a8149810c))
* **api:** Organization API endpoints are now GA ([4fc56d2](https://github.com/anthropics/anthropic-sdk-go/commit/4fc56d20b0d3d647539a152dc75b8627faa1fc06))


### Bug Fixes

* **api:** make memory store description, metadata, archived_at required ([b8bf04b](https://github.com/anthropics/anthropic-sdk-go/commit/b8bf04bdff33841b78daa0e629e9e10805ae21d1))
* **api:** type admin plugin preference and marketplace fields as enums ([9e2de19](https://github.com/anthropics/anthropic-sdk-go/commit/9e2de19e28f3447e5159bbad4926fc158675aee6))
* **client:** redact sensitive headers in DumpRequest and DumpResponse ([f57d275](https://github.com/anthropics/anthropic-sdk-go/commit/f57d27555d3fdcbff3f70ad68d02f121e131a4c6))
* **pagination:** auto-paging continues past an empty page while next_page is set ([2c8cdd7](https://github.com/anthropics/anthropic-sdk-go/commit/2c8cdd779bf2e35c7ec84faebcd61c8a3e6251fa))
* **tools:** stop the session tool runner after any idle that ends the turn ([#413](https://github.com/anthropics/anthropic-sdk-go/issues/413)) ([bb2421f](https://github.com/anthropics/anthropic-sdk-go/commit/bb2421f1a60dd786aa72e917c7323689de5975ff))


### Chores

* **api:** update MCP Tunnels types and descriptions ([1b0aac7](https://github.com/anthropics/anthropic-sdk-go/commit/1b0aac779331bed5801cc60a86ca32eade474778))
* **docs:** remove placeholder enum descriptions ([d156e86](https://github.com/anthropics/anthropic-sdk-go/commit/d156e867a32849273921d95150a3dee2f2d27f24))
* **tests:** platform clients do not mirror the Organization service ([#414](https://github.com/anthropics/anthropic-sdk-go/issues/414)) ([108cfae](https://github.com/anthropics/anthropic-sdk-go/commit/108cfae33d6403a1c6e24e814b152b04a6b5118f))

## 1.76.0 (2026-09-28)

Full Changelog: [v1.75.0...v1.76.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.75.0...v1.76.0)

### Features

* **api:** add between_tools thinking type ([bc5be8f](https://github.com/anthropics/anthropic-sdk-go/commit/bc5be8f56546c9837c82e9e43aea2d71cc2657d4))
* **api:** add claude-sonnet-5-5 ([48993ca](https://github.com/anthropics/anthropic-sdk-go/commit/48993caee92a520b886ba575da96541b9d174898))
* **api:** add include_inherited and source to workspace rate limits ([bd6bb6d](https://github.com/anthropics/anthropic-sdk-go/commit/bd6bb6d16758f3f9db8b81fb44d9934c9e5685f2))
* **api:** add typed event type values to the Managed Agents events list filter ([019b05b](https://github.com/anthropics/anthropic-sdk-go/commit/019b05b2502b992227b734a47e3159c43d18d74d))
* **api:** cache diagnostics GA — diagnostics on Message / MessageCreateParams ([4ea973c](https://github.com/anthropics/anthropic-sdk-go/commit/4ea973c1de4a8411ed92422275f4999ff20c9e0b))


### Bug Fixes

* **client:** pass HTTP client when cloning request config ([cd8f34f](https://github.com/anthropics/anthropic-sdk-go/commit/cd8f34f7aac263031bcee8858654785070fdc28f))
* **client:** retry when the connection drops part-way through a response ([4f7f317](https://github.com/anthropics/anthropic-sdk-go/commit/4f7f317447d60b66adacfc4df5c3b1423544b7b3))
* **client:** send no placeholder filename for unnamed file uploads ([968849c](https://github.com/anthropics/anthropic-sdk-go/commit/968849c3e857e7659700f3fa7488320b570a0222))
* **helpers:** degrade between_tools thinking to disabled on fallback hops ([#410](https://github.com/anthropics/anthropic-sdk-go/issues/410)) ([aa15d36](https://github.com/anthropics/anthropic-sdk-go/commit/aa15d367b5f0dd9d7e3c675d983ce82bc36a93bd))


### Performance Improvements

* **client:** decode SSE streams without per-event allocations ([0f84503](https://github.com/anthropics/anthropic-sdk-go/commit/0f845037b6d99c1937e1b7488261b6f5dbeb4c84))


### Chores

* **ci:** choose the CI runner by repository ([acb082a](https://github.com/anthropics/anthropic-sdk-go/commit/acb082a0e447d33b335c3c36d37b387004dfa987))
* **docs:** clarify that stream: true returns the raw event stream ([5fafdf0](https://github.com/anthropics/anthropic-sdk-go/commit/5fafdf02b20eee5a191792ddbb3e64593f2d01b8))
* **docs:** make Managed Agents actor descriptions resource-neutral ([ae3cc2f](https://github.com/anthropics/anthropic-sdk-go/commit/ae3cc2f504934685775014be5544cfd645d233b3))
* **docs:** restore the research-preview notice on the Dream type ([d95f40a](https://github.com/anthropics/anthropic-sdk-go/commit/d95f40ad68d4777ae00284802b1471af166b73f8))
* **internal:** simplify request execution ([4a68721](https://github.com/anthropics/anthropic-sdk-go/commit/4a687217dc3858e6a1359f421753ec90a0e8e329))


### Documentation

* **api:** prefer each field's own description over its shared type's ([d05f55e](https://github.com/anthropics/anthropic-sdk-go/commit/d05f55e8672adb1c90d977060ee407cebbd98c13))

## 1.75.0 (2026-09-22)

Full Changelog: [v1.74.0...v1.75.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.74.0...v1.75.0)

### Features

* **api:** add support for claude-opus-5-5, inline tool definitions and MCP tool-list pinning (beta) ([0a2186a](https://github.com/anthropics/anthropic-sdk-go/commit/0a2186ac98f0eeaab793393683f523595ce9562a))


### Bug Fixes

* **api:** share one evaluated_permission enum across Managed Agents events ([30e2056](https://github.com/anthropics/anthropic-sdk-go/commit/30e2056334291cb93863907e1429e248babba9bd))
* **client:** preserve extra fields when unmarshalling open-object params ([c29d53b](https://github.com/anthropics/anthropic-sdk-go/commit/c29d53b5c0b137465c2ccf2f207c3a1f52c5f903))
* **tools:** AddTools takes effect straight away ([#406](https://github.com/anthropics/anthropic-sdk-go/issues/406)) ([21e68b2](https://github.com/anthropics/anthropic-sdk-go/commit/21e68b2a30f88149a3d3d5437ead43b9b99c29c5))
* **tools:** leave reply-only params off the tool runner's compaction request ([#404](https://github.com/anthropics/anthropic-sdk-go/issues/404)) ([79ed488](https://github.com/anthropics/anthropic-sdk-go/commit/79ed488496471db4b8cf43eec0f653403b73c96a))


### Chores

* **docs:** add descriptions to the Dreams API reference ([f7b86c8](https://github.com/anthropics/anthropic-sdk-go/commit/f7b86c8c80e5842a4e2712a4c9b6fa7637bee5fb))
* **docs:** add descriptions to the User Profiles API reference ([f7b86c8](https://github.com/anthropics/anthropic-sdk-go/commit/f7b86c8c80e5842a4e2712a4c9b6fa7637bee5fb))
* **docs:** add memory store descriptions to the Managed Agents API reference ([f7b86c8](https://github.com/anthropics/anthropic-sdk-go/commit/f7b86c8c80e5842a4e2712a4c9b6fa7637bee5fb))
* **docs:** improve descriptions in the Dreams API reference ([39392dc](https://github.com/anthropics/anthropic-sdk-go/commit/39392dcb6ab812fdb2f448ce39e526cfae55b9ce))
* **docs:** update diagnostics field descriptions on beta messages ([eb18011](https://github.com/anthropics/anthropic-sdk-go/commit/eb18011f228afa0d3ae9c03a2de7759de59e1b92))


### Documentation

* add path and header parameter descriptions ([09da68f](https://github.com/anthropics/anthropic-sdk-go/commit/09da68fe69827621b6727bbb2a4dd8058785aa6f))

## 1.74.0 (2026-09-18)

Full Changelog: [v1.73.0...v1.74.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.73.0...v1.74.0)

### Features

* **api:** add group with display_name to rate limits, deprecate group_type ([9594cc6](https://github.com/anthropics/anthropic-sdk-go/commit/9594cc6a4665f4c985aac3257fede2207df1fb60))
* **environments:** HandleItem can continue a lease another process already started ([#366](https://github.com/anthropics/anthropic-sdk-go/issues/366)) ([fb8ce32](https://github.com/anthropics/anthropic-sdk-go/commit/fb8ce32754272ab38293b6781c21f30b7bc5c8ae))
* **foundry:** add client for Claude on Microsoft Foundry ([#388](https://github.com/anthropics/anthropic-sdk-go/issues/388)) ([146568e](https://github.com/anthropics/anthropic-sdk-go/commit/146568ea4e15c169a642543b590d8f562785b571))
* **tools:** add CompactBeforeNextTurn() to the tool runner ([#392](https://github.com/anthropics/anthropic-sdk-go/issues/392)) ([d53fb92](https://github.com/anthropics/anthropic-sdk-go/commit/d53fb92f8fb279ce93eec77e8d2ab802919b3c20))


### Bug Fixes

* **bedrock:** split comma-joined anthropic-beta values into separate betas ([#386](https://github.com/anthropics/anthropic-sdk-go/issues/386)) ([d8fc56f](https://github.com/anthropics/anthropic-sdk-go/commit/d8fc56f2550d7a65e74cb1010a4934b0ef809ee1))
* **bedrock:** surface mid-stream exception and error frames as API errors ([#384](https://github.com/anthropics/anthropic-sdk-go/issues/384)) ([511aae2](https://github.com/anthropics/anthropic-sdk-go/commit/511aae21dbd62fed331a150320f83339deb4d12b))


### Chores

* **docs:** add descriptions for enum values and path parameters ([96a07b7](https://github.com/anthropics/anthropic-sdk-go/commit/96a07b7cd3f1f06cf146ee7402dfc3ced6dae335))
* **docs:** clarify the compaction tool_changes and tool change descriptions ([3610ca4](https://github.com/anthropics/anthropic-sdk-go/commit/3610ca4349d54c9ae4290e390326b36db1c1933a))

## 1.73.0 (2026-09-15)

Full Changelog: [v1.72.0...v1.73.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.72.0...v1.73.0)

### Features

* **api:** add compaction parameter and signed compaction blocks (beta) ([e8fde9a](https://github.com/anthropics/anthropic-sdk-go/commit/e8fde9afd82cee16e02087e841b71aa0ecb3e272))
* **api:** add enum types for workspace data-residency geo fields ([2a6278f](https://github.com/anthropics/anthropic-sdk-go/commit/2a6278fa27de822c890a31d0892f5893241cc9c8))
* **api:** add thinking_mismatch_allowed entries to input_transformations (beta) ([94f69a4](https://github.com/anthropics/anthropic-sdk-go/commit/94f69a4aa5ae9b2c903253f595479c66644b7b7c))
* **api:** add url_sources to the web fetch tool ([739316b](https://github.com/anthropics/anthropic-sdk-go/commit/739316b7d5ab31d3cbceac94d0b3ba402acf339a))
* **api:** add workspace_id parameter to user profiles methods ([2fe76c4](https://github.com/anthropics/anthropic-sdk-go/commit/2fe76c4530ff2983c9e238af50a943cd600f6f36))


### Bug Fixes

* **api:** use one input transformation type for message and delta event ([4ce03aa](https://github.com/anthropics/anthropic-sdk-go/commit/4ce03aa55e5dd3e641a2b8cb718b6f14d289c3bc))
* **tests:** compare the input transformation reason as a string ([e1c9fb6](https://github.com/anthropics/anthropic-sdk-go/commit/e1c9fb63ed684b10f0d1359551a0072b83b60421))


### Chores

* **docs:** clarify that session_thread_id on tool use events is informational ([4c1ee73](https://github.com/anthropics/anthropic-sdk-go/commit/4c1ee731395e6b40102649cea4d2e268612dd5ce))
* **docs:** correct the compaction beta's parameter descriptions ([5716f68](https://github.com/anthropics/anthropic-sdk-go/commit/5716f68cc18cb09ab5ae346b2eb73115a80bb77c))
* **internal:** move the default HTTP client constructor into internal/requestconfig ([ffb85e5](https://github.com/anthropics/anthropic-sdk-go/commit/ffb85e57ba2c81192924c6caefe413afc9f9ddaf))
* **tests:** stop the mock server without failing a passing test run ([b03bf9d](https://github.com/anthropics/anthropic-sdk-go/commit/b03bf9d6f60110397e9ea0c87e4552d1c5aa7ec0))


### Documentation

* **api:** add descriptions to enum constants ([2fc6555](https://github.com/anthropics/anthropic-sdk-go/commit/2fc655561317842364184d533b5fc47e565b3a38))
* **api:** clarify usage.iterations entry typing under server-side fallback ([1661494](https://github.com/anthropics/anthropic-sdk-go/commit/166149402e1270b11b760701fbb0e24606a445c7))
* **api:** fix typo in temperature deprecation message ([6295557](https://github.com/anthropics/anthropic-sdk-go/commit/62955577a03d3bcc9f4181a3e03b7b8236c07ae5))
* stop documenting unions with their first variant's description ([e8d63c8](https://github.com/anthropics/anthropic-sdk-go/commit/e8d63c8535b6f552ae9a8b7412a0e0f3eeef24d3))

## 1.72.0 (2026-09-10)

Full Changelog: [v1.71.0...v1.72.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.71.0...v1.72.0)

### Features

* **api:** add auto mode tool permissions for Managed Agents ([f72f8e3](https://github.com/anthropics/anthropic-sdk-go/commit/f72f8e3045a46146c057f48a2fb9118f8e252c6d))
* **api:** add content_too_large web_fetch tool error code ([21646a7](https://github.com/anthropics/anthropic-sdk-go/commit/21646a70b2e35e188857ac6062e58b93e09f165c))
* **api:** add the user-profiles-2026-09-04 beta value and external_user_details to user profiles ([33a5b11](https://github.com/anthropics/anthropic-sdk-go/commit/33a5b11339caaa90f0d835f4b087cf2c783bda36))
* **api:** support mounting public GitHub repositories without an authorization_token in Managed Agents sessions ([bc1c282](https://github.com/anthropics/anthropic-sdk-go/commit/bc1c282a682069e1dab497a0aa81f7aa6e871c3d))


### Chores

* **docs:** correct the environment scope field description ([e12b6ee](https://github.com/anthropics/anthropic-sdk-go/commit/e12b6ee2cc63da47bb4c283b71c376dead9b755b))
* **internal:** restore package version ([960768e](https://github.com/anthropics/anthropic-sdk-go/commit/960768ed89c21cd4aa910bcc23fe71319c81f487))
* **internal:** stop stamping the package version into generated files ([8455921](https://github.com/anthropics/anthropic-sdk-go/commit/8455921d87aae0ab2ec6cae613dc481f694c381d))
* **tests:** restore empty test package marker files ([9f6d405](https://github.com/anthropics/anthropic-sdk-go/commit/9f6d405972d6a921c8e50152a589721c3ac4cd18))

## 1.71.0 (2026-09-04)

Full Changelog: [v1.70.1...v1.71.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.70.1...v1.71.0)

### Features

* **api:** add named types for organization compliance settings state ([5ce34ff](https://github.com/anthropics/anthropic-sdk-go/commit/5ce34ff6744be9469ff660bb51779b3765cdbaa7))


### Chores

* **examples:** refresh platform model IDs ([#327](https://github.com/anthropics/anthropic-sdk-go/issues/327)) ([4b064a1](https://github.com/anthropics/anthropic-sdk-go/commit/4b064a166c425daf0b213339aed86b3f0e105c75))
* **tests:** reword the skip reason on the path-level query param tests ([c0b3d71](https://github.com/anthropics/anthropic-sdk-go/commit/c0b3d7111a3e0e4b1d22464a4ad442472f3f0a7b))

## 1.70.1 (2026-09-03)

Full Changelog: [v1.70.0...v1.70.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.70.0...v1.70.1)

## 1.70.0 (2026-09-02)

Full Changelog: [v1.69.0...v1.70.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.69.0...v1.70.0)

### Features

* **api:** add support for sending a workspace ID on more endpoints ([75477bf](https://github.com/anthropics/anthropic-sdk-go/commit/75477bf9202c59854d9f82fa6b55faeaaea78987))


### Bug Fixes

* **client:** surface non-JSON error response bodies in error messages ([7e89315](https://github.com/anthropics/anthropic-sdk-go/commit/7e8931517d165cf37f713e9184427b1b35135fe4))


### Chores

* **internal:** narrower codeowners scope ([24487eb](https://github.com/anthropics/anthropic-sdk-go/commit/24487eb8eef39a28cd4710af7e9e00e7049ddd14))
* **internal:** revert codeowners change ([0717fba](https://github.com/anthropics/anthropic-sdk-go/commit/0717fbac8fff3802f52190b6472e44fc804598ef))


### Documentation

* **api:** update a few doc strings ([5c4b77b](https://github.com/anthropics/anthropic-sdk-go/commit/5c4b77b0563a03a1017d97a04ca103cbc023c799))

## 1.69.0 (2026-09-01)

Full Changelog: [v1.68.0...v1.69.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.68.0...v1.69.0)

### Features

* **api:** beta user profiles: add external_user_onboarded_at, remove relationship in favor of access_type ([d8b0de6](https://github.com/anthropics/anthropic-sdk-go/commit/d8b0de6b1490f1b80b293104205cdcc88810dd6c))
* **api:** manual updates ([b508af4](https://github.com/anthropics/anthropic-sdk-go/commit/b508af4edc3efbccb98eed4fda2854bf16977a8c))
* **api:** organization compliance settings, user-profile order_by, memory-store and toolset schema updates ([ee32922](https://github.com/anthropics/anthropic-sdk-go/commit/ee32922c1a52580862d8e5c3a59a6f2076503b88))


### Bug Fixes

* **client:** send only the base name of a file's path as its multipart filename ([fd15b77](https://github.com/anthropics/anthropic-sdk-go/commit/fd15b776141d978f26f042f65c799ce604624f84))


### Documentation

* **changelog:** detail the beta files/skills GA-shape change ([#426](https://github.com/anthropics/anthropic-sdk-go/issues/426)) ([3612d4c](https://github.com/anthropics/anthropic-sdk-go/commit/3612d4c4da501cfe17c05ada3cbbdb50852556bb))

## 1.68.0 (2026-08-27)

Full Changelog: [v1.67.0...v1.68.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.67.0...v1.68.0)

### Features

* **api:** beta files/skills namespaces use GA shapes; drop dated beta header pins ([90ee202](https://github.com/anthropics/anthropic-sdk-go/commit/90ee2021beb22c765c81fa958e6e48c4d65de756))

  The beta Files and Skills services (`client.Beta.Files`, `client.Beta.Skills`) no longer send the `files-api-2025-04-14` / `skills-2025-10-02` headers and return the same shapes as `client.Files` / `client.Skills` (with `Beta`-prefixed type names). Requests that still send those headers on raw HTTP keep receiving the beta shapes.

  Changes in the beta services:
  - `client.Beta.Skills.Delete()` now deletes a Skill together with all of its versions (previously refused while any version existed). It returns `BetaDeletedSkill` (was `BetaSkillDeleteResponse`).
  - Beta Messages type `BetaSkill` (container skill reference with `SkillID`, `Type`, `Version`) is renamed `BetaContainerSkill`, and `BetaSkillType` is renamed `BetaContainerSkillType`; the request-side `BetaSkillParams` keeps its name. `BetaSkill` now names the Skill object returned by `client.Beta.Skills.New()` / `Get()` / `List()` (replacing `BetaSkillNewResponse` / `BetaSkillGetResponse` / `BetaSkillListResponse`), and skill versions are `BetaSkillVersion` / `BetaDeletedSkillVersion` (replacing `BetaSkillVersion*Response`).
  - `client.Beta.Files.List()` returns `pagination.PageCursor[BetaFileMetadata]` (with `Data` / `NextPage`) and `BetaFileListParams` paginates with `Page` / `IDs` (was `pagination.Page[BetaFileMetadata]` with `Data`, `HasMore`, `FirstID`, `LastID` and `BeforeID` / `AfterID`); `ListAutoPaging()` now returns `pagination.PageCursorAutoPager[BetaFileMetadata]`. `BetaSkill` uses `DisplayName` (was `DisplayTitle`, also on `BetaSkillNewParams`) and `LatestVersionID` (was `LatestVersion`), and `BetaSkillVersion` is addressed by its `skver_…` `ID` (the Unix-timestamp `Version` field is gone).

  Migration guides: [Migrate from `files-api-2025-04-14`](https://platform.claude.com/docs/en/build-with-claude/files#migrate-from-files-api-2025-04-14) · [Migrate from `skills-2025-10-02`](https://platform.claude.com/docs/en/build-with-claude/skills-guide#migrate-from-skills-2025-10-02)


### Bug Fixes

* **bedrock:** leave non-JSON request bodies untouched ([#337](https://github.com/anthropics/anthropic-sdk-go/issues/337)) ([3a2e758](https://github.com/anthropics/anthropic-sdk-go/commit/3a2e7588b3a7b4097f40d749f09f0d866f626b96))
* **client:** report Windows correctly in X-Stainless-OS header ([ceb299f](https://github.com/anthropics/anthropic-sdk-go/commit/ceb299f7374d266f2d4c5d782d7a6dc6c5e0065b))
* **client:** retry attempts that hit the per-request timeout ([49b9527](https://github.com/anthropics/anthropic-sdk-go/commit/49b952780a9c20e9a70d598beef31e99269b4e46))
* **sessions:** deliver completed tool calls when the runner terminates ([#322](https://github.com/anthropics/anthropic-sdk-go/issues/322)) ([642d6a0](https://github.com/anthropics/anthropic-sdk-go/commit/642d6a049eca71161125d23f8d6772f76f339f05))
* **sessions:** read event fields via variant accessors in session helpers ([#336](https://github.com/anthropics/anthropic-sdk-go/issues/336)) ([fb7ec8a](https://github.com/anthropics/anthropic-sdk-go/commit/fb7ec8a1331ddd1712a260a1d68a7b9662e884f8))
* **tools:** let read return a view_range of a file over the size cap ([#341](https://github.com/anthropics/anthropic-sdk-go/issues/341)) ([33d4f9d](https://github.com/anthropics/anthropic-sdk-go/commit/33d4f9da6ed4249b8b09e608ad5fef4bad69031b))
* **webhooks:** require headers to be passed to `unwrap()` ([9a1023a](https://github.com/anthropics/anthropic-sdk-go/commit/9a1023a9d92b95ea642d1dd49758f797f3fa1af2))


### Documentation

* **api:** clarify pagination on the organization rate-limit list endpoints ([0b6ba47](https://github.com/anthropics/anthropic-sdk-go/commit/0b6ba47c8008566ba0ba8a900cf3ac033ef2fa2b))

## 1.67.0 (2026-08-26)

Full Changelog: [v1.66.0...v1.67.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.66.0...v1.67.0)

### Features

* **api:** add `updates` thinking display mode (beta) ([44fa7a6](https://github.com/anthropics/anthropic-sdk-go/commit/44fa7a6b087cb1b4355647b7ecb42c46eb6f1dba))
* **api:** add missing anthropic-beta values ([118b499](https://github.com/anthropics/anthropic-sdk-go/commit/118b499229b44363152577e2bbf45d2f90ef3983))
* **api:** add support for Organization API endpoints ([713c567](https://github.com/anthropics/anthropic-sdk-go/commit/713c567ef716aa62f9b0fadb24b3aaf8fb506095))


### Bug Fixes

* **messages:** add missing ToParam methods and exhaustiveness test ([#245](https://github.com/anthropics/anthropic-sdk-go/issues/245)) ([e385915](https://github.com/anthropics/anthropic-sdk-go/commit/e385915879ab975b0c31476088bdac6d59a9fc4f))
* **tools:** keep the tool runner going on pause_turn ([#250](https://github.com/anthropics/anthropic-sdk-go/issues/250)) ([2fa015b](https://github.com/anthropics/anthropic-sdk-go/commit/2fa015bb89d7a07bbeb416aec85246f353eb4c98))


### Chores

* **docs:** clarify skill version `latest` support and memory version retention ([c5d5ac4](https://github.com/anthropics/anthropic-sdk-go/commit/c5d5ac46543c149dfd9ec5948ab99421104572aa))
* **internal:** cancel superseded CI runs ([5413684](https://github.com/anthropics/anthropic-sdk-go/commit/541368421db45277ee3cea803c1a1705fdcfe2f2))


### Documentation

* **api:** clarify session thread agent and usage.iterations compaction descriptions (beta) ([e017f63](https://github.com/anthropics/anthropic-sdk-go/commit/e017f63e48aad5fef6f98ebdd5f9cbf93db33845))

## 1.66.0 (2026-08-19)

Full Changelog: [v1.65.0...v1.66.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.65.0...v1.66.0)

### Features

* **api:** managed agents web search config and self hosted sandbox memory ([694b03a](https://github.com/anthropics/anthropic-sdk-go/commit/694b03a4a6e3318b0a6175ff988f635049187f29))

## 1.65.0 (2026-08-19)

Full Changelog: [v1.64.0...v1.65.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.64.0...v1.65.0)

### Features

* **api:** Files and Skills APIs are now GA; add computer use and browser use toolsets ([e7be7af](https://github.com/anthropics/anthropic-sdk-go/commit/e7be7af468408ca98adae858777d47a71487c4f8))

## 1.64.0 (2026-08-18)

Full Changelog: [v1.63.1...v1.64.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.63.1...v1.64.0)

### Features

* **api:** additions to files and memory stores ([5c105da](https://github.com/anthropics/anthropic-sdk-go/commit/5c105daf4a37f0731775cbd7ec273d54b743ad40))
* **api:** updates to skill, files, and user profiles ([a0061d6](https://github.com/anthropics/anthropic-sdk-go/commit/a0061d65983357dc4957eed0d3db767a565ba806))


### Bug Fixes

* **api:** remove unsupported mid_conv_system content block ([bced0f9](https://github.com/anthropics/anthropic-sdk-go/commit/bced0f9ac92c24943141bb3b12c93b3bd4f6416e))
* **session-runner:** retry tool-result sends for at least the lease TTL ([#299](https://github.com/anthropics/anthropic-sdk-go/issues/299)) ([ebc9533](https://github.com/anthropics/anthropic-sdk-go/commit/ebc9533f6f2769d77621e9baabbcc32600b7b050))
* **tool-runner:** forward the server-assigned container on follow-up requests ([#277](https://github.com/anthropics/anthropic-sdk-go/issues/277)) ([860620c](https://github.com/anthropics/anthropic-sdk-go/commit/860620c47a6a38bb6156321e29faa9fd4462c0b1))
* **toolrunner:** don't yield the final message twice from All() ([#314](https://github.com/anthropics/anthropic-sdk-go/issues/314)) ([1e418f0](https://github.com/anthropics/anthropic-sdk-go/commit/1e418f091d043f68e252bfef91b1e1e37a95cb6d))


### Chores

* **internal:** remove leftover prism references ([a1d9eab](https://github.com/anthropics/anthropic-sdk-go/commit/a1d9eabf77975e8242f5b7623e202abae7547fe5))

## 1.63.1 (2026-08-13)

Full Changelog: [v1.63.0...v1.63.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.63.0...v1.63.1)

### Bug Fixes

* **auth:** pin token exchange to the configured base URL and skip auth for other origins ([#258](https://github.com/anthropics/anthropic-sdk-go/issues/258)) ([6e4141c](https://github.com/anthropics/anthropic-sdk-go/commit/6e4141c68b5da647436ec07f76b69efd3cb87ed4))
* **client:** apply stop_details from every message_delta when accumulating ([#253](https://github.com/anthropics/anthropic-sdk-go/issues/253)) ([c197a64](https://github.com/anthropics/anthropic-sdk-go/commit/c197a64a24952321446ca9353dfa5c6b4744d53f))
* **client:** properly render maxLength and maxItems in generated schemas ([84a57f5](https://github.com/anthropics/anthropic-sdk-go/commit/84a57f524e1ff5a861a1a4a94f7f2b80fde7cd10))
* **sessions:** post "(no output)" for empty text tool results instead of an empty text block ([#236](https://github.com/anthropics/anthropic-sdk-go/issues/236)) ([a588842](https://github.com/anthropics/anthropic-sdk-go/commit/a5888424590b0e02304fb70e4f35fdeeb9dceb93))


### Chores

* **ci:** run breaking-change detection as a ci.yml job on every push ([29aebdb](https://github.com/anthropics/anthropic-sdk-go/commit/29aebdb5be201df32a4a3a71352f1a2f69ed2768))


### Documentation

* **api:** clarify that user profile name is optional for resold profiles ([1039f95](https://github.com/anthropics/anthropic-sdk-go/commit/1039f956732621fb1d533d9ea277291e4dec4bee))

## 1.63.0 (2026-08-10)

Full Changelog: [v1.62.0...v1.63.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.62.0...v1.63.0)

### Features

* **api:** add output_behavior to dream creation (create a new memory store or update the input store in place) ([ba999d5](https://github.com/anthropics/anthropic-sdk-go/commit/ba999d5edc6711e43e35ee2c2eb25c75fa478ebf))


### Bug Fixes

* **client:** add models ([a662a31](https://github.com/anthropics/anthropic-sdk-go/commit/a662a3168902606ef12dfc0bafbe68c04cbe21a1))
* symlink-loop paths, special archive members, and 409 retry in the agent toolset and environment worker ([#226](https://github.com/anthropics/anthropic-sdk-go/issues/226)) ([82aa034](https://github.com/anthropics/anthropic-sdk-go/commit/82aa034b6cc238b2edbd88c451899f9f7bf1b02b))
* **vertex:** preserve a user-supplied HTTP client by wrapping its transport with Google auth ([#242](https://github.com/anthropics/anthropic-sdk-go/issues/242)) ([8e85a8e](https://github.com/anthropics/anthropic-sdk-go/commit/8e85a8e7a522138521d7a0091b7bad9da131f4f2))

## 1.62.0 (2026-08-06)

Full Changelog: [v1.61.0...v1.62.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.61.0...v1.62.0)

### Features

* **api:** add `mid-conversation-tool-changes-2026-07-01` beta ([f53c3d3](https://github.com/anthropics/anthropic-sdk-go/commit/f53c3d36b9bca3ea057b25b85be2ac62c0d18125))
* **api:** add support for session budgets, advisor tool, pinned inference location and skills auto-loading from GitHub ([89c04c2](https://github.com/anthropics/anthropic-sdk-go/commit/89c04c2e2b10a5a7c3b6601a52c280c12b5fda41))


### Bug Fixes

* **client:** preserve wire-faithful JSON in accumulated streaming messages ([#197](https://github.com/anthropics/anthropic-sdk-go/issues/197)) ([9a01ac0](https://github.com/anthropics/anthropic-sdk-go/commit/9a01ac02821ec5e5b4d248121a8518eafb10389d))
* **jsonl:** prevent silent truncation of large results, and don't panic on close ([#203](https://github.com/anthropics/anthropic-sdk-go/issues/203)) ([77dd33d](https://github.com/anthropics/anthropic-sdk-go/commit/77dd33d1ee59db8a02cab29c91f746671152c566))
* **tools:** name tool refusals and a dead shell so they can be matched ([#213](https://github.com/anthropics/anthropic-sdk-go/issues/213)) ([da87d4d](https://github.com/anthropics/anthropic-sdk-go/commit/da87d4dc2782efe7f73a502a65375820aaed226e))


### Chores

* **api:** remove retired Claude Opus 4.1 models ([85fdf3b](https://github.com/anthropics/anthropic-sdk-go/commit/85fdf3b214891bcd0f14a08fdf4aca7b884e1132))
* **docs:** small updates to descriptions ([487e6ea](https://github.com/anthropics/anthropic-sdk-go/commit/487e6ea4e4e0ca8faf20c999f127ac8a0578e9a6))
* **docs:** updates to a few documentation strings ([03dc511](https://github.com/anthropics/anthropic-sdk-go/commit/03dc511df2319f61a2988a73bfce54262d0ced6d))

## 1.61.0 (2026-07-24)

Full Changelog: [v1.60.0...v1.61.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.60.0...v1.61.0)

### Features

* **api:** add claude-opus-5 model ([bb7dc83](https://github.com/anthropics/anthropic-sdk-go/commit/bb7dc8379e9acf920d865c3a63eedfdbabf8f976))
* **api:** add tool addition/removal blocks and tool_change events ([bb7dc83](https://github.com/anthropics/anthropic-sdk-go/commit/bb7dc8379e9acf920d865c3a63eedfdbabf8f976))
* **api:** expand client-side fallback credit token types and add server-side fallbacks default option ([bb7dc83](https://github.com/anthropics/anthropic-sdk-go/commit/bb7dc8379e9acf920d865c3a63eedfdbabf8f976))

## 1.60.0 (2026-07-23)

Full Changelog: [v1.59.0...v1.60.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.59.0...v1.60.0)

### Features

* **api:** add new stop reason 'model_context_window_exceeded' ([94caa5d](https://github.com/anthropics/anthropic-sdk-go/commit/94caa5dd2c259b4fac101f4ee44632157669fa23))


### Bug Fixes

* **apijson:** correct unmarshaling for param types ([#73](https://github.com/anthropics/anthropic-sdk-go/issues/73)) ([661be2e](https://github.com/anthropics/anthropic-sdk-go/commit/661be2e4d0e956585ca0d5474675d55dfc6a079a))
* **client:** escape HTML in RawJSON overrides of nested properties ([3b163e2](https://github.com/anthropics/anthropic-sdk-go/commit/3b163e2c1453b127801abe67745d6109c6ee0b2c))
* refer to the CLI as `ant` in auth error messages ([#194](https://github.com/anthropics/anthropic-sdk-go/issues/194)) ([d6508c7](https://github.com/anthropics/anthropic-sdk-go/commit/d6508c729ea131600b758bd140a49548c6d30946))

## 1.59.0 (2026-07-22)

Full Changelog: [v1.58.1...v1.59.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.58.1...v1.59.0)

### Features

* **api:** add support for Managed Agents model effort, initial session events, and threads delta streaming ([abca19a](https://github.com/anthropics/anthropic-sdk-go/commit/abca19a766bd7dadcd3cdb12a97d62c4861b29dd))

## 1.58.1 (2026-07-21)

Full Changelog: [v1.58.0...v1.58.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.58.0...v1.58.1)

### Bug Fixes

* **client:** copy all citation fields in ToParam conversions ([#191](https://github.com/anthropics/anthropic-sdk-go/issues/191)) ([26ac1f9](https://github.com/anthropics/anthropic-sdk-go/commit/26ac1f9c150b980b5df4c0b3c826ecde38f2affe))
* **vertex:** default to the cloud-platform scope in WithGoogleAuth ([#190](https://github.com/anthropics/anthropic-sdk-go/issues/190)) ([7931e70](https://github.com/anthropics/anthropic-sdk-go/commit/7931e705abad1f245d7362cbc17ef281647b0bb9))


### Chores

* **api:** add support for new refusal category ([f77159c](https://github.com/anthropics/anthropic-sdk-go/commit/f77159cf64b7965f6c6be42ae2d25fb690c134c2))
* **docs:** small updates ([576dc36](https://github.com/anthropics/anthropic-sdk-go/commit/576dc36ce84f1a842a728fcb11636342407b3f63))
* **docs:** small updates ([f618082](https://github.com/anthropics/anthropic-sdk-go/commit/f6180825ac983aebfb0d0e09e3784145698d4cdc))
* **internal:** codegen related update ([03fee5d](https://github.com/anthropics/anthropic-sdk-go/commit/03fee5d99295612792d12d60e5fca0a798e723d5))

## 1.58.0 (2026-07-16)

Full Changelog: [v1.57.0...v1.58.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.57.0...v1.58.0)

### Features

* **api:** add support for MCP Tunnels ([3465b89](https://github.com/anthropics/anthropic-sdk-go/commit/3465b897f12872663b0f61c0c3edb277e2efbe44))

## 1.57.0 (2026-07-10)

Full Changelog: [v1.56.0...v1.57.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.56.0...v1.57.0)

### Features

* **api:** add support for dreaming ([3736bf0](https://github.com/anthropics/anthropic-sdk-go/commit/3736bf0740c2b88d72f478df5fb7f13856f4beaa))
* **tools:** gate session tool calls on evaluated_permission ([#151](https://github.com/anthropics/anthropic-sdk-go/issues/151)) ([4d85a6f](https://github.com/anthropics/anthropic-sdk-go/commit/4d85a6f2b0629b35630cf7560bc24d9d8cc8fa45))


### Bug Fixes

* **helpers:** distinguish canonical agent.message events from open previews ([#118](https://github.com/anthropics/anthropic-sdk-go/issues/118)) ([c49c17c](https://github.com/anthropics/anthropic-sdk-go/commit/c49c17c06ba2e646d5dd54c7614a7fa05becabd1))


### Chores

* **docs:** small updates to field descriptions ([61bc396](https://github.com/anthropics/anthropic-sdk-go/commit/61bc39690bc241eb4747626c0f0344e9b9e1b11f))
* **docs:** update model example ([937a29c](https://github.com/anthropics/anthropic-sdk-go/commit/937a29cb229173f5009bda6a1b71889ed6a8103a))
* **docs:** updates to descriptions and examples ([2c59f79](https://github.com/anthropics/anthropic-sdk-go/commit/2c59f7908e86a5dfc1f702120b56bbe2a07ae020))

## 1.56.0 (2026-07-02)

Full Changelog: [v1.55.1...v1.56.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.55.1...v1.56.0)

### Features

* **api:** add agent-memory-2026-07-22 beta header ([5bcfda4](https://github.com/anthropics/anthropic-sdk-go/commit/5bcfda43d70d05ea124f6b6efa678807b8aba064))

## 1.55.1 (2026-07-01)

Full Changelog: [v1.55.0...v1.55.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.55.0...v1.55.1)

### Chores

* **api:** remove some nonfunctional types from the SDKs ([9bd3d09](https://github.com/anthropics/anthropic-sdk-go/commit/9bd3d099c5c5cb69f7011376a63a882216d30fcb))

## 1.55.0 (2026-06-30)

Full Changelog: [v1.54.0...v1.55.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.54.0...v1.55.0)

### Features

* **api:** add support for Managed Agents event delta streaming, agent overrides, reverse pagination, vault credential injection scoping, and agent and deployment webhook events ([021ef45](https://github.com/anthropics/anthropic-sdk-go/commit/021ef45adcc13691ce8e8f234b9b5ae387a565ae))

## 1.54.0 (2026-06-30)

Full Changelog: [v1.53.0...v1.54.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.53.0...v1.54.0)

### Features

* **api:** add support for claude-sonnet-5 ([232cfe6](https://github.com/anthropics/anthropic-sdk-go/commit/232cfe6f8889dc30dd759a4027e95f5c9ece46d1))


### Bug Fixes

* **agenttoolset:** allow absolute paths that resolve inside workdir ([#93](https://github.com/anthropics/anthropic-sdk-go/issues/93)) ([3735258](https://github.com/anthropics/anthropic-sdk-go/commit/3735258e449804336781339ef25fa7008fc8717f))

## 1.53.0 (2026-06-29)

Full Changelog: [v1.52.0...v1.53.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.52.0...v1.53.0)

### Features

* **api:** add support for 20260318 web fetch and support tools ([6396455](https://github.com/anthropics/anthropic-sdk-go/commit/6396455a220b3e37cc87ce44b6d1e615d6386c74))


### Chores

* **api:** accept user profile ID's when counting tokens ([d31ba27](https://github.com/anthropics/anthropic-sdk-go/commit/d31ba27f74d9a39dcaaabe8dc0d37b5b811c150c))
* **docs:** updates to descriptions and example values ([cb00f34](https://github.com/anthropics/anthropic-sdk-go/commit/cb00f34a3c75e9f183d569321ff2de6da8efc29c))

## 1.52.0 (2026-06-24)

Full Changelog: [v1.51.1...v1.52.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.51.1...v1.52.0)

### Features

* **client:** add support for system.message streaming events ([7bb296d](https://github.com/anthropics/anthropic-sdk-go/commit/7bb296db56de13140605495642cf72889f829ed8))


### Chores

* **api:** add support for new refusal category ([46f8625](https://github.com/anthropics/anthropic-sdk-go/commit/46f86259a94c1d43a21b3d44dd5eb40e9d4b3e13))
* **api:** add support for sending User Profile ID in request headers ([5cab486](https://github.com/anthropics/anthropic-sdk-go/commit/5cab486af669c06349d03bb66f0214557422561c))

## 1.51.1 (2026-06-18)

Full Changelog: [v1.51.0...v1.51.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.51.0...v1.51.1)

### Bug Fixes

* **helpers:** single source for x-stainless-helper, append semantics, and tag the fallback middleware ([#88](https://github.com/anthropics/anthropic-sdk-go/issues/88)) ([ebbdb7d](https://github.com/anthropics/anthropic-sdk-go/commit/ebbdb7dea37b15cdd055c53806a51e06422847fe))

## 1.51.0 (2026-06-18)

Full Changelog: [v1.50.2...v1.51.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.50.2...v1.51.0)

### Features

* **api:** add support for new code_execution_20260120 tool ([f54a4a8](https://github.com/anthropics/anthropic-sdk-go/commit/f54a4a8e6f9c271b2b31e0cf504cdab8005f28c4))

## 1.50.2 (2026-06-15)

Full Changelog: [v1.50.1...v1.50.2](https://github.com/anthropics/anthropic-sdk-go/compare/v1.50.1...v1.50.2)

### Chores

* **api:** remove retired models from API and SDKs ([11f5c82](https://github.com/anthropics/anthropic-sdk-go/commit/11f5c8239cb11351c5f42aac6bb12c0dc8fdccd2))

## 1.50.1 (2026-06-09)

Full Changelog: [v1.50.0...v1.50.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.50.0...v1.50.1)

### Bug Fixes

* **api:** add `frontier_llm` refusal category ([9ebbaf7](https://github.com/anthropics/anthropic-sdk-go/commit/9ebbaf76a334618a062f787bd4937e3370cb117c))

## 1.50.0 (2026-06-09)

Full Changelog: [v1.49.0...v1.50.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.49.0...v1.50.0)

### Features

* **api:** add support for Managed Agents deployments and environment variable credentials ([f72e1d8](https://github.com/anthropics/anthropic-sdk-go/commit/f72e1d84cf3b6d2319c083d8ae814dcae236f217))

## 1.49.0 (2026-06-09)

Full Changelog: [v1.48.0...v1.49.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.48.0...v1.49.0)

### Features

* **api:** add support for claude-mythos-5 and claude-fable-5, with support for server-side fallbacks on refusal ([782f223](https://github.com/anthropics/anthropic-sdk-go/commit/782f2239803f6c0b65a9b23a7efe7e12059ac8a0))
* **client:** adds client-side fallbacks middleware for API providers that do not support server-side fallbacks ([782f223](https://github.com/anthropics/anthropic-sdk-go/commit/782f2239803f6c0b65a9b23a7efe7e12059ac8a0))


### Bug Fixes

* 3p middleware ordering ([#38](https://github.com/anthropics/anthropic-sdk-go/issues/38)) ([8f47086](https://github.com/anthropics/anthropic-sdk-go/commit/8f47086cb6094c7c6ba06a7b9d94d56ead5ba295))

## 1.48.0 (2026-06-06)

Full Changelog: [v1.47.0...v1.48.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.47.0...v1.48.0)

### Features

* **api:** small updates to Managed Agents types ([3ebeea5](https://github.com/anthropics/anthropic-sdk-go/commit/3ebeea5856ea9a024ff77d22847f0109da2dd334))

## 1.47.0 (2026-06-05)

Full Changelog: [v1.46.0...v1.47.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.46.0...v1.47.0)

### Features

* **api:** mark Claude Opus 4.1 as deprecated ([64b20dc](https://github.com/anthropics/anthropic-sdk-go/commit/64b20dc87c2062ece15e2a46904eac00e6eae737))
* require Go 1.24 ([#11](https://github.com/anthropics/anthropic-sdk-go/issues/11)) ([00fae19](https://github.com/anthropics/anthropic-sdk-go/commit/00fae190db05135e3de11acd30c5ed30f2f94811))


### Bug Fixes

* **streaming:** accumulate content block events by index ([#6](https://github.com/anthropics/anthropic-sdk-go/issues/6)) ([2161a38](https://github.com/anthropics/anthropic-sdk-go/commit/2161a381e70df6e5a00c00f841711151ab170ef9))
* **streaming:** carry encrypted_content through beta compaction accumulator ([#875](https://github.com/anthropics/anthropic-sdk-go/issues/875)) ([13fa611](https://github.com/anthropics/anthropic-sdk-go/commit/13fa61165159653ee1f3cc63a4df2d1c5dab7970))
* **streaming:** carry stop_details and usage fields through beta message_delta ([#879](https://github.com/anthropics/anthropic-sdk-go/issues/879)) ([d432c9f](https://github.com/anthropics/anthropic-sdk-go/commit/d432c9fb538442ccce72bfbee4f4d69d18d1acf2))
* **streaming:** carry stop_details and usage fields through message_delta ([#877](https://github.com/anthropics/anthropic-sdk-go/issues/877)) ([e2fcc35](https://github.com/anthropics/anthropic-sdk-go/commit/e2fcc3583f9a9fa37ce5b1a1fc5f55391c2e9199))
* support invopop/jsonschema v0.14.0 (switch to pb33f/ordered-map) ([#10](https://github.com/anthropics/anthropic-sdk-go/issues/10)) ([af018a7](https://github.com/anthropics/anthropic-sdk-go/commit/af018a7c71e0edc0c84561f0fe2a68e81627b38c))


### Chores

* **internal:** fix artifact url ([fd4cde3](https://github.com/anthropics/anthropic-sdk-go/commit/fd4cde3e00290d169e6435ae098dd73f57ac8991))
* **internal:** fix branch names ([e1730cd](https://github.com/anthropics/anthropic-sdk-go/commit/e1730cd3865db09b5be7e5a32d9c57a94ba6e27f))
* **internal:** update private repo name ([29f7468](https://github.com/anthropics/anthropic-sdk-go/commit/29f7468ec0d2bda6fe9c84e00be04e3d7ad34d25))


### Documentation

* point security reports to Anthropic's HackerOne program ([#9](https://github.com/anthropics/anthropic-sdk-go/issues/9)) ([c143385](https://github.com/anthropics/anthropic-sdk-go/commit/c143385a80838daaa3d416ce553c23f6a18f7657))

## 1.46.0 (2026-05-28)

Full Changelog: [v1.45.0...v1.46.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.45.0...v1.46.0)

### Features

* **api:** Add support for claude-opus-4-8, mid-conversation system blocks, and usage.output_tokens_details ([4cd860b](https://github.com/anthropics/anthropic-sdk-go/commit/4cd860b8bd5365709f7f86466f449797a5f01875))
* support custom file size caps ([#876](https://github.com/anthropics/anthropic-sdk-go/issues/876)) ([99634e8](https://github.com/anthropics/anthropic-sdk-go/commit/99634e85815be2215a8beb05f2deeec895133b3b))


### Chores

* **examples:** rename managed-agents private-sandbox-worker to self-hosted-sandbox-worker ([#873](https://github.com/anthropics/anthropic-sdk-go/issues/873)) ([07d3e46](https://github.com/anthropics/anthropic-sdk-go/commit/07d3e461f094d40a1bcf25fa8cefee7a90835193))


### Documentation

* replace literal newlines ([cbb7ea5](https://github.com/anthropics/anthropic-sdk-go/commit/cbb7ea55b131f492753ce9fdcfc73df2847daafd))

## 1.45.0 (2026-05-21)

Full Changelog: [v1.44.1...v1.45.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.44.1...v1.45.0)

### Features

* **api:** Add support for thinking-token-count beta for estimated tokens in thinking block deltas when streaming ([dedeb6d](https://github.com/anthropics/anthropic-sdk-go/commit/dedeb6d263a651d63c95bd360befbd53dd26ec12))

## 1.44.1 (2026-05-19)

Full Changelog: [v1.44.0...v1.44.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.44.0...v1.44.1)

### Bug Fixes

* **runner:** skip tool calls SessionToolRunner does not own ([93afc65](https://github.com/anthropics/anthropic-sdk-go/commit/93afc65f2f1b811d760f2e5149e13dd5eb328f79))

## 1.44.0 (2026-05-19)

Full Changelog: [v1.43.0...v1.44.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.43.0...v1.44.0)

### Features

* **client:** Add support for self-hosted sandboxes in CMA with sandbox helpers ([34354c4](https://github.com/anthropics/anthropic-sdk-go/commit/34354c43f329852a88682bb6665a1453754d61be))

## 1.43.0 (2026-05-13)

Full Changelog: [v1.42.0...v1.43.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.42.0...v1.43.0)

### Features

* **api:** Add BetaManagedAgentsSearchResultBlock types ([498fafc](https://github.com/anthropics/anthropic-sdk-go/commit/498fafcadd46be3a53e24ca2e7c40d00da6361bd))
* **api:** Add support for cache diagnostics beta ([eac032f](https://github.com/anthropics/anthropic-sdk-go/commit/eac032f440e19fe9407d856dc4494029c606cd3d))
* **client:** add compatibility aliases for old type names ([38e1f89](https://github.com/anthropics/anthropic-sdk-go/commit/38e1f89eeffeb40295a5796c97d9966ab1a8703b))
* **client:** add compatibility aliases for old type names ([a98b0fb](https://github.com/anthropics/anthropic-sdk-go/commit/a98b0fb44693ee6c4bcd7575414b1cab0fc114c7))
* **client:** optimize json encoder for internal types ([f379c42](https://github.com/anthropics/anthropic-sdk-go/commit/f379c4255c6485a02afb8136d84f1cf995794a08))


### Bug Fixes

* **structured outputs:** allowlist enum, const, pattern, allOf in transformSchema ([#823](https://github.com/anthropics/anthropic-sdk-go/issues/823)) ([d368786](https://github.com/anthropics/anthropic-sdk-go/commit/d3687868eb9c40427c731b12e9291ddeeb74f557))


### Chores

* **api:** spec updates ([502b9f1](https://github.com/anthropics/anthropic-sdk-go/commit/502b9f13f72a691c3b440c66d964a25caf2db8e1))
* fix standard webhooks version ([#842](https://github.com/anthropics/anthropic-sdk-go/issues/842)) ([1fdda46](https://github.com/anthropics/anthropic-sdk-go/commit/1fdda46d63004bfec8c977319554cb609a0b4041))
* **internal:** simplify release-please config ([69da3d6](https://github.com/anthropics/anthropic-sdk-go/commit/69da3d60e46540256c75fc2a0d1b1814ed608dfc))

## 1.42.0 (2026-05-11)

Full Changelog: [v1.41.0...v1.42.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.41.0...v1.42.0)

### Features

* **aws:** Add AWS client for Claude Platform on AWS ([596baf4](https://github.com/anthropics/anthropic-sdk-go/commit/596baf4d3811bc48d24f3e298573581c861384b1))


### Bug Fixes

* **examples:** update examples dependencies ([e832b79](https://github.com/anthropics/anthropic-sdk-go/commit/e832b79299ddee8c48cc8f77c83203f58e17b9ec))
* **go:** avoid panic when http.DefaultTransport is wrapped ([6b75bef](https://github.com/anthropics/anthropic-sdk-go/commit/6b75bef5a2cd15a969b5d787498e550f6f039719))


### Chores

* **client:** update dependency checksums ([64c1d95](https://github.com/anthropics/anthropic-sdk-go/commit/64c1d9502775801539ea492f29784a89535226bd))
* go mod tidy ([#816](https://github.com/anthropics/anthropic-sdk-go/issues/816)) ([09b5f9c](https://github.com/anthropics/anthropic-sdk-go/commit/09b5f9cc4965ed3ca5b458996db3c030d66482c4))
* **internal:** codegen related update ([6e83495](https://github.com/anthropics/anthropic-sdk-go/commit/6e83495da8dfb2efb905213204627483b4afc3e2))
* **internal:** codegen related update ([34d1379](https://github.com/anthropics/anthropic-sdk-go/commit/34d1379207570fd26f7a262a960c424adf8d265d))
* **internal:** codegen related update ([c068475](https://github.com/anthropics/anthropic-sdk-go/commit/c068475a5c67c7b0d544195b4a62187c4e35c578))
* redact api-key headers in debug logs ([46a074f](https://github.com/anthropics/anthropic-sdk-go/commit/46a074f588c30c2a88e6f46093be606b37dd3fef))
* redact api-key headers in debug logs ([1fe2ebb](https://github.com/anthropics/anthropic-sdk-go/commit/1fe2ebbb5d1f458f7013aec5c61e31ae2b52e619))

## 1.41.0 (2026-05-06)

Full Changelog: [v1.40.0...v1.41.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.40.0...v1.41.0)

### Features

* **api:** add support for Managed Agents multiagents and outcomes, webhooks, vault validation ([33762b0](https://github.com/anthropics/anthropic-sdk-go/commit/33762b055b2ef20d09a3764bb69d183fcf283b18))
* **mcp:** add mcp tool helpers ([#752](https://github.com/anthropics/anthropic-sdk-go/issues/752)) ([4edf9f5](https://github.com/anthropics/anthropic-sdk-go/commit/4edf9f5cbc10f0acc7e11ae6b248c20be606ac63))


### Bug Fixes

* **api:** Adjust webhook configuration ([8b2f194](https://github.com/anthropics/anthropic-sdk-go/commit/8b2f194315cc5bc9d723ea682e94a2a216ed57cd))

## 1.40.0 (2026-05-05)

Full Changelog: [v1.39.0...v1.40.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.39.0...v1.40.0)

### Features

* **client:** allow targeting a workspace for OIDC federation token exchange ([6bf66ac](https://github.com/anthropics/anthropic-sdk-go/commit/6bf66ac19fa598800549ea188e849d0d45f632ea))

## 1.39.0 (2026-05-04)

Full Changelog: [v1.38.0...v1.39.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.38.0...v1.39.0)

### Features

* **api:** improve Managed Agents APIs ([eadf509](https://github.com/anthropics/anthropic-sdk-go/commit/eadf509d8ea79d3f0db7cbdbf3ade6f24aaeb76f))
* **client:** add Workload Identity Federation, interactive OAuth, and auth profiles ([0f0cc01](https://github.com/anthropics/anthropic-sdk-go/commit/0f0cc0191f3bc059f22939644a0584662c469305))
* **go:** add default http client with timeout ([b81c287](https://github.com/anthropics/anthropic-sdk-go/commit/b81c28758ee76db006216b771ff3803adf4cbefb))
* support setting headers via env ([641015d](https://github.com/anthropics/anthropic-sdk-go/commit/641015da9ea17c4ef2696857d6b4eb4cdb4f854e))


### Bug Fixes

* **client:** add 10 min timeout ([#770](https://github.com/anthropics/anthropic-sdk-go/issues/770)) ([917fe19](https://github.com/anthropics/anthropic-sdk-go/commit/917fe19c2591586d9c14fd5916bb95f713ab0c8f))


### Chores

* avoid embedding reflect.Type for dead code elimination ([11168b4](https://github.com/anthropics/anthropic-sdk-go/commit/11168b403a3b3ab2d7b3edc023faf214d9eededd))

## 1.38.0 (2026-04-23)

Full Changelog: [v1.37.0...v1.38.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.37.0...v1.38.0)

### Features

* add Type() method to API errors for error kind identification ([#676](https://github.com/anthropics/anthropic-sdk-go/issues/676)) ([0db1712](https://github.com/anthropics/anthropic-sdk-go/commit/0db1712b237930416461c2411d263e6d1150d957))
* **api:** CMA Memory public beta ([180e00c](https://github.com/anthropics/anthropic-sdk-go/commit/180e00cdc4863a6a64986e03fed9eb4a04117f40))
* structured outputs via Schema any with auto-parse ([#759](https://github.com/anthropics/anthropic-sdk-go/issues/759)) ([46073d8](https://github.com/anthropics/anthropic-sdk-go/commit/46073d8f489a88fdf5ebf33163e4f0d364759eae))


### Bug Fixes

* **api:** fix errors in api spec ([e47c178](https://github.com/anthropics/anthropic-sdk-go/commit/e47c178b3ee1b5c47834239635b5a3abdff9a432))
* **api:** restore missing features ([0fc6fac](https://github.com/anthropics/anthropic-sdk-go/commit/0fc6fac141980cfce023ce2d0b30175980741db0))


### Chores

* **internal:** more robust bootstrap script ([5bde204](https://github.com/anthropics/anthropic-sdk-go/commit/5bde204d267187622a5228330235c9c048abeae1))
* **tests:** bump steady to v0.22.1 ([4578c15](https://github.com/anthropics/anthropic-sdk-go/commit/4578c15e9a2f6ed05a05acfa608083c3a893d6dd))

## 1.37.0 (2026-04-16)

Full Changelog: [v1.36.0...v1.37.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.36.0...v1.37.0)

### Features

* **api:** add claude-opus-4-7, token budgets and user_profiles ([6e758a9](https://github.com/anthropics/anthropic-sdk-go/commit/6e758a9e9ebde8298100869e9fb60c276aeb2572))

## 1.36.0 (2026-04-14)

Full Changelog: [v1.35.1...v1.36.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.35.1...v1.36.0)

### Features

* **api:** mark Sonnet and Opus 4 as deprecated ([fc49d21](https://github.com/anthropics/anthropic-sdk-go/commit/fc49d213a3de80dd37836ef3ede4199943a81b12))
* **bedrock:** use auth header for mantle client ([#734](https://github.com/anthropics/anthropic-sdk-go/issues/734)) ([629eec1](https://github.com/anthropics/anthropic-sdk-go/commit/629eec1290d19ccfb529eca411324bc9a8673e00))

## 1.35.1 (2026-04-13)

Full Changelog: [v1.35.0...v1.35.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.35.0...v1.35.1)

### Bug Fixes

* **streaming:** add missing events ([227b83e](https://github.com/anthropics/anthropic-sdk-go/commit/227b83eeb617185d16547f466e1a0b8c120d2f79))

## 1.35.0 (2026-04-10)

Full Changelog: [v1.34.0...v1.35.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.34.0...v1.35.0)

### Features

* vertex eu region ([#740](https://github.com/anthropics/anthropic-sdk-go/issues/740)) ([e8bda03](https://github.com/anthropics/anthropic-sdk-go/commit/e8bda03b9488abe87a9bc819dfb090fa3d72f554))


### Bug Fixes

* **tools:** convert tool response type to array ([#748](https://github.com/anthropics/anthropic-sdk-go/issues/748)) ([3a18787](https://github.com/anthropics/anthropic-sdk-go/commit/3a18787a46fb9188752240a4730a17eb3eb72cb8))


### Documentation

* update examples ([aff7b24](https://github.com/anthropics/anthropic-sdk-go/commit/aff7b24064036f9b8c069f3587d4992aaecd685a))

## 1.34.0 (2026-04-09)

Full Changelog: [v1.33.0...v1.34.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.33.0...v1.34.0)

### Features

* **api:** Add beta advisor tool ([3a6ddba](https://github.com/anthropics/anthropic-sdk-go/commit/3a6ddba23f7763d502c0bdd0842f0f90bb662c7e))

## 1.33.0 (2026-04-08)

Full Changelog: [v1.32.0...v1.33.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.32.0...v1.33.0)

### Features

* **api:** add support for Claude Managed Agents ([722b2ac](https://github.com/anthropics/anthropic-sdk-go/commit/722b2accb2ad73715639dd03339e14345304d5fc))

## 1.32.0 (2026-04-07)

Full Changelog: [v1.31.0...v1.32.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.31.0...v1.32.0)

### Features

* **bedrock:** add AnthropicBedrockMantle client ([#704](https://github.com/anthropics/anthropic-sdk-go/issues/704)) ([058e8fa](https://github.com/anthropics/anthropic-sdk-go/commit/058e8fa51bcdaf3eaa8d9c4dfb51606647eb6fae))

## 1.31.0 (2026-04-07)

Full Changelog: [v1.30.0...v1.31.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.30.0...v1.31.0)

### Features

* **api:** Add support for claude-mythos-preview ([7144a65](https://github.com/anthropics/anthropic-sdk-go/commit/7144a657108e2194c0ac1a667aef49c0a06e6af3))

## 1.30.0 (2026-04-03)

Full Changelog: [v1.29.0...v1.30.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.29.0...v1.30.0)

### Features

* **vertex:** add support for US multi-region endpoint ([6f40457](https://github.com/anthropics/anthropic-sdk-go/commit/6f404579492f3502a818118797557678b703cefa))

## 1.29.0 (2026-04-01)

Full Changelog: [v1.28.0...v1.29.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.28.0...v1.29.0)

### Features

* **api:** add structured stop_details to message responses ([1053799](https://github.com/anthropics/anthropic-sdk-go/commit/1053799aca55f0986a2e7728a4490e0cc0b99f50))


### Chores

* **internal:** client updates ([531283d](https://github.com/anthropics/anthropic-sdk-go/commit/531283d7a49e249062dd5e095774ce163550c3ae))

## 1.28.0 (2026-03-31)

Full Changelog: [v1.27.1...v1.28.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.27.1...v1.28.0)

### Features

* **internal:** support comma format in multipart form encoding ([97ed8a1](https://github.com/anthropics/anthropic-sdk-go/commit/97ed8a14ccbe7e37464a2932a57ce986da967f08))


### Bug Fixes

* bump buger/jsonparser to v1.1.2 (GO-2026-4514) ([#665](https://github.com/anthropics/anthropic-sdk-go/issues/665)) ([96565eb](https://github.com/anthropics/anthropic-sdk-go/commit/96565ebd58e078a60eacd4437dfc3f1f599a7a1e))
* prevent duplicate ? in query params ([0afa75c](https://github.com/anthropics/anthropic-sdk-go/commit/0afa75c82abdf5a34f4ca129457f8078c0c483a4))
* **types:** generate shared enum types that are not referenced by other schemas ([5dc86f2](https://github.com/anthropics/anthropic-sdk-go/commit/5dc86f2b8369ff472a9bbbc6c4ff701006f1f72f))


### Chores

* **ci:** run builds on CI even if only spec metadata changed ([010a16f](https://github.com/anthropics/anthropic-sdk-go/commit/010a16f68d58c7d1187393f77a3c26cc92d5af65))
* **ci:** skip lint on metadata-only changes ([8cc7cec](https://github.com/anthropics/anthropic-sdk-go/commit/8cc7cec0512d4b1298beacf11b23d0eebdabe468))
* **ci:** support opting out of skipping builds on metadata-only commits ([adc7184](https://github.com/anthropics/anthropic-sdk-go/commit/adc71844b3b3e5773d213ec0751fdbe48976a537))
* **client:** fix multipart serialisation of Default() fields ([3fc3613](https://github.com/anthropics/anthropic-sdk-go/commit/3fc36133b89aa264b2c94407e10596d20251695a))
* **internal:** bump go toolchain to go1.25.8 to address std lib vulnerabilities ([e3feecb](https://github.com/anthropics/anthropic-sdk-go/commit/e3feecb7d0bf74892dd5a4fd13911bda38fead2a))
* **internal:** support default value struct tag ([fc68556](https://github.com/anthropics/anthropic-sdk-go/commit/fc68556dad8696182ebb519be3bc2cba598bd9a8))
* **internal:** update gitignore ([e2a5dd1](https://github.com/anthropics/anthropic-sdk-go/commit/e2a5dd16ed98b30e2b08c3856f8255c5653adac1))
* remove unnecessary error check for url parsing ([6d42216](https://github.com/anthropics/anthropic-sdk-go/commit/6d422163c7e240045339b16a0b9b2a6d6231a123))
* **tests:** bump steady to v0.19.4 ([3ca1569](https://github.com/anthropics/anthropic-sdk-go/commit/3ca1569b286f1e138b4517a77ee25b379707ce35))
* **tests:** bump steady to v0.19.5 ([7364e49](https://github.com/anthropics/anthropic-sdk-go/commit/7364e49eeeb34e4750dbdad7bd5d50e518025355))
* **tests:** bump steady to v0.19.6 ([28ebd01](https://github.com/anthropics/anthropic-sdk-go/commit/28ebd015e3eb072f571937322b938dd0ea39713d))
* **tests:** bump steady to v0.19.7 ([77fc869](https://github.com/anthropics/anthropic-sdk-go/commit/77fc869429038406b543b60d8c39fee09f2aa5c7))
* **tests:** bump steady to v0.20.1 ([e52beb5](https://github.com/anthropics/anthropic-sdk-go/commit/e52beb539f44912d839ba9f95b407c5bb9a42bd8))
* **tests:** bump steady to v0.20.2 ([3a20191](https://github.com/anthropics/anthropic-sdk-go/commit/3a20191368126e38d1cb47cd737cd8642c311a33))
* update docs for api:"required" ([aa0a03a](https://github.com/anthropics/anthropic-sdk-go/commit/aa0a03aa573cc1565dcffae2d079bbd18aa4c69b))

## 1.27.1 (2026-03-18)

Full Changelog: [v1.27.0...v1.27.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.27.0...v1.27.1)

### Chores

* **internal:** regenerate SDK with no functional changes ([c963fd0](https://github.com/anthropics/anthropic-sdk-go/commit/c963fd0fd1e591bfd572f100a3a444ba40fe4ad4))
* **internal:** tweak CI branches ([95e3410](https://github.com/anthropics/anthropic-sdk-go/commit/95e3410a6892afae8b1b4631d05b5bfd4bf12eb2))

## 1.27.0 (2026-03-16)

Full Changelog: [v1.26.0...v1.27.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.26.0...v1.27.0)

### Features

* **api:** change array_format to brackets ([ca5ae6e](https://github.com/anthropics/anthropic-sdk-go/commit/ca5ae6eaf8243aece877d33eb88653db2e439a36))
* **api:** chore(config): clean up model enum list ([#31](https://github.com/anthropics/anthropic-sdk-go/issues/31)) ([1db4ea7](https://github.com/anthropics/anthropic-sdk-go/commit/1db4ea7956259bb217bc2523a5244b6029c4bd15))
* **api:** GA thinking-display-setting ([1924af2](https://github.com/anthropics/anthropic-sdk-go/commit/1924af22e00fad68ccf31a3809c8cab8d442c048))
* **api:** remove publishing section from cli target ([514282e](https://github.com/anthropics/anthropic-sdk-go/commit/514282e1728881f7ef4c6782f3000ca0ec632d53))
* **tests:** update mock server ([cf24ced](https://github.com/anthropics/anthropic-sdk-go/commit/cf24ced2844da5d0f645e7a2afbabb936c891892))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([32ee053](https://github.com/anthropics/anthropic-sdk-go/commit/32ee05317970d99df3147c65c2055efabe354472))
* **client:** update model reference from claude-3-7-sonnet-latest to claude-sonnet-4-5 ([2f42e73](https://github.com/anthropics/anthropic-sdk-go/commit/2f42e7336295d898d18c66ddd6f9f70bab108cc6))


### Chores

* **client:** reorganize code in Messages files to lead to less conflicts ([c677bb5](https://github.com/anthropics/anthropic-sdk-go/commit/c677bb58a3da8f17f0dbc630b5b28faed995aa6b))
* **internal:** codegen related update ([c978aac](https://github.com/anthropics/anthropic-sdk-go/commit/c978aacf53bbcf6555ba97bdc6bdfc9be9d8f98d))
* **internal:** codegen related update ([4ac31a2](https://github.com/anthropics/anthropic-sdk-go/commit/4ac31a2fb9dc45a41bcbaa25dfbf8848119768ec))
* **internal:** codegen related update ([5b2b2fa](https://github.com/anthropics/anthropic-sdk-go/commit/5b2b2fa276ad9365ddcb53270f307db05e5b6363))
* **internal:** codegen related update ([9678c6c](https://github.com/anthropics/anthropic-sdk-go/commit/9678c6c5d375f66cb569a537a0766a5ed4d8f7f0))
* **internal:** codegen related update ([f6035d2](https://github.com/anthropics/anthropic-sdk-go/commit/f6035d2bb0c50cf97cea78fb3fe854289b11a34c))
* **internal:** codegen related update ([9246bbb](https://github.com/anthropics/anthropic-sdk-go/commit/9246bbb15553cee531b5caef2c7876e84a8fe8f2))
* **internal:** move custom custom `json` tags to `api` ([4392627](https://github.com/anthropics/anthropic-sdk-go/commit/4392627107c43726c242923c16b0f5ac2b432082))
* **tests:** unskip tests that are now supported in steady ([b0ca374](https://github.com/anthropics/anthropic-sdk-go/commit/b0ca37403486c65ae171d2b330ff82c938fe9b58))


### Documentation

* streamline README, centralize documentation at docs.anthropic.com ([33f6943](https://github.com/anthropics/anthropic-sdk-go/commit/33f69431abd96025134d8967c20a1f313af3382d)), closes [#587](https://github.com/anthropics/anthropic-sdk-go/issues/587)

## 1.26.0 (2026-02-19)

Full Changelog: [v1.25.1...v1.26.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.25.1...v1.26.0)

### Features

* **api:** Add top-level cache control (automatic caching) ([75f9f70](https://github.com/anthropics/anthropic-sdk-go/commit/75f9f70045587c458ec2e3491b4eb88bc3329e9e))
* **client:** add BetaToolRunner for automatic tool use loops ([#603](https://github.com/anthropics/anthropic-sdk-go/issues/603)) ([e44128a](https://github.com/anthropics/anthropic-sdk-go/commit/e44128a1a3c1d9b4710b4a024ace8121258b32b6))


### Chores

* **internal:** codegen related update ([6247d2f](https://github.com/anthropics/anthropic-sdk-go/commit/6247d2febe87242ee9d3ba49875ff62a5be9a626))

## 1.25.1 (2026-02-19)

Full Changelog: [v1.25.0...v1.25.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.25.0...v1.25.1)

### Bug Fixes

* **client:** use correct format specifier for header serialization ([9115a61](https://github.com/anthropics/anthropic-sdk-go/commit/9115a6154d0b1ba94370911822986b2ef8584e9a))

## 1.25.0 (2026-02-18)

Full Changelog: [v1.24.0...v1.25.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.24.0...v1.25.0)

### Features

* **api:** fix shared UserLocation and error code types ([cb98cd0](https://github.com/anthropics/anthropic-sdk-go/commit/cb98cd00c359c0181d7b39bdb057e7b06015aa33))

## 1.24.0 (2026-02-18)

Full Changelog: [v1.23.0...v1.24.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.23.0...v1.24.0)

### Features

* **api:** manual updates ([54d01f5](https://github.com/anthropics/anthropic-sdk-go/commit/54d01f5187ef9ec49f803edfe643bf1bf1e91072))

## 1.23.0 (2026-02-17)

Full Changelog: [v1.22.1...v1.23.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.22.1...v1.23.0)

### Features

* **api:** Releasing claude-sonnet-4-6 ([782d5a5](https://github.com/anthropics/anthropic-sdk-go/commit/782d5a5dc4c1f63cfef3afc5d257b08f8cf3fadc))


### Bug Fixes

* **api:** fix spec errors ([15e6a5a](https://github.com/anthropics/anthropic-sdk-go/commit/15e6a5a0b4fb426f126f7b26b087709ea7ba00ac))
* remove duplicate ServerToolUseBlock struct declaration ([#595](https://github.com/anthropics/anthropic-sdk-go/issues/595)) ([d4ece8a](https://github.com/anthropics/anthropic-sdk-go/commit/d4ece8ae310dd0369a5ea05671295ae2c23a53d9))

## 1.22.1 (2026-02-10)

Full Changelog: [v1.22.0...v1.22.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.22.0...v1.22.1)

### Bug Fixes

* **encoder:** correctly serialize NullStruct ([1435f8a](https://github.com/anthropics/anthropic-sdk-go/commit/1435f8ac4d272561c7e689cc6bb4e3794414ba57))

## 1.22.0 (2026-02-07)

Full Changelog: [v1.21.0...v1.22.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.21.0...v1.22.0)

### Features

* **api:** enabling fast-mode in claude-opus-4-6 ([ebe6433](https://github.com/anthropics/anthropic-sdk-go/commit/ebe6433768cab86dcc02b71159aaa347a8d473ec))

## 1.21.0 (2026-02-05)

Full Changelog: [v1.20.0...v1.21.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.20.0...v1.21.0)

### Features

* **api:** Release Claude Opus 4.6, adaptive thinking, and other features ([e899e64](https://github.com/anthropics/anthropic-sdk-go/commit/e899e64cd402eb004909d632e68acc4b0587f53c))


### Chores

* **ci:** remove claude-code-review workflow ([31db702](https://github.com/anthropics/anthropic-sdk-go/commit/31db70249f691b161f326f550dc26cdcce54dd30))

## 1.20.0 (2026-01-29)

Full Changelog: [v1.19.0...v1.20.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.19.0...v1.20.0)

### Features

* **api:** add support for Structured Outputs in the Messages API ([10c3821](https://github.com/anthropics/anthropic-sdk-go/commit/10c382188df98d7b045aec525bdc47f3df25d576))
* **api:** migrate sending message format in output_config rather than output_format ([f996db4](https://github.com/anthropics/anthropic-sdk-go/commit/f996db402bc1f868b11d877014a6c51d977c557f))
* **client:** add a convenient param.SetJSON helper ([427514e](https://github.com/anthropics/anthropic-sdk-go/commit/427514ea6dde81f4eb374967577b5a4cf380f627))
* **encoder:** support bracket encoding form-data object members ([eaaeadf](https://github.com/anthropics/anthropic-sdk-go/commit/eaaeadf6dd67119ca4406f0fb0337c16d9011b8f))


### Bug Fixes

* **accumulator:** revert to marshal accumulator on stop events ([#563](https://github.com/anthropics/anthropic-sdk-go/issues/563)) ([096a8a8](https://github.com/anthropics/anthropic-sdk-go/commit/096a8a8b20b530359c214e06272938bcf8a98c59))
* **client:** retain streaming when user sets request body ([6d073fe](https://github.com/anthropics/anthropic-sdk-go/commit/6d073fe49f351c26c7f3fa8337e661c6a3600c68))
* **docs:** add missing pointer prefix to api.md return types ([23aaf6d](https://github.com/anthropics/anthropic-sdk-go/commit/23aaf6de59f0c13c79dbe4fc1d764b47cfd83834))
* **mcp:** correct code tool API endpoint ([6c8a083](https://github.com/anthropics/anthropic-sdk-go/commit/6c8a0831e6f084d316179a9288c4fa1c5420ea59))
* rename param to avoid collision ([6d1cf75](https://github.com/anthropics/anthropic-sdk-go/commit/6d1cf75d5a407d5eb19c70e3778ab82bca74d0d5))
* streaming endpoints should pass through errors correctly ([e584c87](https://github.com/anthropics/anthropic-sdk-go/commit/e584c87ec001ee8991ca17b8236a6ef3deb78ea7))
* **to-param:** remove panics and add cases ([#524](https://github.com/anthropics/anthropic-sdk-go/issues/524)) ([f689816](https://github.com/anthropics/anthropic-sdk-go/commit/f6898163047854d39cec7c08ec5ab993bab463fc))


### Chores

* add float64 to valid types for RegisterFieldValidator ([b6bec73](https://github.com/anthropics/anthropic-sdk-go/commit/b6bec73c5ed18698884b990fc3dc6398a3784177))
* **ci:** Add Claude Code GitHub Workflow ([a151836](https://github.com/anthropics/anthropic-sdk-go/commit/a151836056343974d15eda64180fc776ba0f169d))
* **client:** improve example values ([8af69b8](https://github.com/anthropics/anthropic-sdk-go/commit/8af69b851f4a60334ed75542c2eacbe69c01893c))
* **client:** mark claude-3-5-haiku as deprecated ([dcac65c](https://github.com/anthropics/anthropic-sdk-go/commit/dcac65c8dd82f232c2997456319c16357874f37b))
* elide duplicate aliases ([c8e2ee1](https://github.com/anthropics/anthropic-sdk-go/commit/c8e2ee14de53b5636eadccb2a890e4464e30b8d4))
* **internal:** codegen related update ([931c976](https://github.com/anthropics/anthropic-sdk-go/commit/931c9769f1ff0557a8eff333463e1847b15f7953))
* **internal:** update `actions/checkout` version ([3bd83ec](https://github.com/anthropics/anthropic-sdk-go/commit/3bd83eca53f1ec0b759c2568601286405821dcbc))
* **internal:** use different example values for some enums ([f2d46b8](https://github.com/anthropics/anthropic-sdk-go/commit/f2d46b87de1a57ed1790cad3134b5e340f22fd73))

## 1.19.0 (2025-11-24)

Full Changelog: [v1.18.1...v1.19.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.18.1...v1.19.0)

### Features

* **api:** adds support for Claude Opus 4.5, Effort, Advance Tool Use Features, Autocompaction, and Computer Use v5 ([a03391c](https://github.com/anthropics/anthropic-sdk-go/commit/a03391cb00b8c78c79fd8bfe447f00d78f37db25))

## 1.18.1 (2025-11-19)

Full Changelog: [v1.18.0...v1.18.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.18.0...v1.18.1)

### Bug Fixes

* **structured outputs:** use correct beta header ([09ec0a6](https://github.com/anthropics/anthropic-sdk-go/commit/09ec0a647b1a108bb7c74e4c7b1016502ca781bb))

## 1.18.0 (2025-11-14)

Full Changelog: [v1.17.0...v1.18.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.17.0...v1.18.0)

### Features

* **api:** add support for structured outputs beta ([fb9cfb4](https://github.com/anthropics/anthropic-sdk-go/commit/fb9cfb4e4b571d5fec7da9874610aa8820aee80c))


### Chores

* bump gjson version ([69b5e0e](https://github.com/anthropics/anthropic-sdk-go/commit/69b5e0e40757884bece66397fb6ca769f4e00118))

## 1.17.0 (2025-11-05)

Full Changelog: [v1.16.0...v1.17.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.16.0...v1.17.0)

### Features

* **bedrock:** re-route beta headers through request body ([00a2bf3](https://github.com/anthropics/anthropic-sdk-go/commit/00a2bf35b34aa49f1514493cf0638b467c4f4eec))


### Chores

* **internal:** grammar fix (it's -&gt; its) ([687bc29](https://github.com/anthropics/anthropic-sdk-go/commit/687bc299cacb84349eb2684df46994c06f9ba962))

## 1.16.0 (2025-10-29)

Full Changelog: [v1.15.0...v1.16.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.15.0...v1.16.0)

### Features

* **api:** add ability to clear thinking in context management ([6082754](https://github.com/anthropics/anthropic-sdk-go/commit/6082754e9b6a04570a93efdb5339853c71f1fe94))

## 1.15.0 (2025-10-28)

Full Changelog: [v1.14.0...v1.15.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.14.0...v1.15.0)

### Features

* **api:** adding support for agent skills ([5660b52](https://github.com/anthropics/anthropic-sdk-go/commit/5660b5252a4de07f3343c9089b148b16cda794d4))


### Chores

* **api:** mark older sonnet models as deprecated ([f13c5bd](https://github.com/anthropics/anthropic-sdk-go/commit/f13c5bd18ebb169c59913985537ca025634ef7eb))

## 1.14.0 (2025-10-15)

Full Changelog: [v1.13.0...v1.14.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.13.0...v1.14.0)

### Features

* **api:** manual updates ([3eac8aa](https://github.com/anthropics/anthropic-sdk-go/commit/3eac8aaee0dbb3f4a5e30b039d60503614365a82))


### Chores

* **client:** add context-management-2025-06-27 beta header ([eeba6fa](https://github.com/anthropics/anthropic-sdk-go/commit/eeba6fa95ca9eedf16897b413950fc5f80d0d8cb))
* **client:** add model-context-window-exceeded-2025-08-26 beta header ([7d5a37d](https://github.com/anthropics/anthropic-sdk-go/commit/7d5a37d895b769739d23b6e91f6c0a806cade710))

## 1.13.0 (2025-09-29)

Full Changelog: [v1.12.0...v1.13.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.12.0...v1.13.0)

### Features

* **api:** adds support for Claude Sonnet 4.5 and context management features ([3d5d51a](https://github.com/anthropics/anthropic-sdk-go/commit/3d5d51ad6ee64b34c7cc361a9dfd6f45966987dd))


### Bug Fixes

* bugfix for setting JSON keys with special characters ([c868b92](https://github.com/anthropics/anthropic-sdk-go/commit/c868b921190f8d371cc93d12e019daf5a7463306))
* **internal:** unmarshal correctly when there are multiple discriminators ([ecc3ce3](https://github.com/anthropics/anthropic-sdk-go/commit/ecc3ce31a9ed98b8f2b66b5e1489fce510528f77))
* use slices.Concat instead of sometimes modifying r.Options ([88e7186](https://github.com/anthropics/anthropic-sdk-go/commit/88e7186cad944290498a3381c829df36d26a1cce))


### Chores

* bump minimum go version to 1.22 ([87af8f3](https://github.com/anthropics/anthropic-sdk-go/commit/87af8f397ae68ce72a76a07a735d21495aad8799))
* do not install brew dependencies in ./scripts/bootstrap by default ([c689348](https://github.com/anthropics/anthropic-sdk-go/commit/c689348cc4b5ec7ab3512261e4e3cc50d208a02c))
* **internal:** fix tests ([bfc6eaf](https://github.com/anthropics/anthropic-sdk-go/commit/bfc6eafeff58664f0d6f155f96286f3993e60f89))
* update more docs for 1.22 ([d67c50d](https://github.com/anthropics/anthropic-sdk-go/commit/d67c50d49082b4b28bdabc44943853431cd5205c))

## 1.12.0 (2025-09-10)

Full Changelog: [v1.11.0...v1.12.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.11.0...v1.12.0)

### Features

* **api:** adds support for web_fetch_20250910 tool ([6d5e237](https://github.com/anthropics/anthropic-sdk-go/commit/6d5e2370e14e1d125ebebcf741b721e88dc0e810))


### Chores

* tmp ([07b65e9](https://github.com/anthropics/anthropic-sdk-go/commit/07b65e9b178a1c280fc96e3f2a7bf30bd9932329))

## 1.11.0 (2025-09-05)

Full Changelog: [v1.10.0...v1.11.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.10.0...v1.11.0)

### Features

* **api:** adds support for Documents in tool results ([7161c2c](https://github.com/anthropics/anthropic-sdk-go/commit/7161c2ce9843b80374186dc83fd84a8dfebda45f))


### Bug Fixes

* **client:** fix issue in Go with nested document content params ([b442cc3](https://github.com/anthropics/anthropic-sdk-go/commit/b442cc3fd41ee53a18f8ccec868ae1057dae53a8))
* use release please annotations on more places ([31a09b0](https://github.com/anthropics/anthropic-sdk-go/commit/31a09b07991cc92d38517c80320d154246779a76))

## 1.10.0 (2025-09-02)

Full Changelog: [v1.9.1...v1.10.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.9.1...v1.10.0)

### Features

* **api:** makes 1 hour TTL Cache Control generally available ([c28a9a3](https://github.com/anthropics/anthropic-sdk-go/commit/c28a9a3272acb1973f2a2fb768157ab27a8f440d))
* **client:** adds support for code-execution-2025-08-26 tool ([066a126](https://github.com/anthropics/anthropic-sdk-go/commit/066a126a92a8e09f10742f13e0db36724a96c788))
* use custom decoder for []ContentBlockParamUnion ([#464](https://github.com/anthropics/anthropic-sdk-go/issues/464)) ([4731597](https://github.com/anthropics/anthropic-sdk-go/commit/473159792468018c709da311d7ac27139cf851e6))


### Bug Fixes

* close body before retrying ([c970e10](https://github.com/anthropics/anthropic-sdk-go/commit/c970e10ff45c04c38a5a2c87fe85a8c191e06f80))


### Chores

* deprecate older claude-3-5 sonnet models ([#453](https://github.com/anthropics/anthropic-sdk-go/issues/453)) ([e49d59b](https://github.com/anthropics/anthropic-sdk-go/commit/e49d59b14be89dcfb858b565e5183ecf9c1e246b))

## 1.9.1 (2025-08-12)

Full Changelog: [v1.9.0...v1.9.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.9.0...v1.9.1)

## 1.9.0 (2025-08-12)

Full Changelog: [v1.8.0...v1.9.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.8.0...v1.9.0)

### Features

* **betas:** add context-1m-2025-08-07 ([c086118](https://github.com/anthropics/anthropic-sdk-go/commit/c086118c9acd55ec711b29a08f165b358e56332b))


### Chores

* **internal:** detect breaking changes when removing endpoints ([91ea519](https://github.com/anthropics/anthropic-sdk-go/commit/91ea5197646ffd3d807610f11bab8726092e7a4b))
* **internal:** update comment in script ([de412b0](https://github.com/anthropics/anthropic-sdk-go/commit/de412b007a097ce7d3231e0ccdf7d57572f78199))
* update @stainless-api/prism-cli to v5.15.0 ([555556f](https://github.com/anthropics/anthropic-sdk-go/commit/555556f4ce77d406e904733b30c782039dacb837))

## 1.8.0 (2025-08-08)

Full Changelog: [v1.7.0...v1.8.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.7.0...v1.8.0)

### Features

* **api:** search result content blocks ([0907804](https://github.com/anthropics/anthropic-sdk-go/commit/0907804ae58405abc4f4c0acb76464da3abdd00b))
* **client:** support optional json html escaping ([8da877c](https://github.com/anthropics/anthropic-sdk-go/commit/8da877cb04c62d081d36a1f8cb5eea7922a396ce))

## 1.7.0 (2025-08-05)

Full Changelog: [v1.6.2...v1.7.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.6.2...v1.7.0)

### Features

* **api:** add claude-opus-4-1-20250805 ([72c9d29](https://github.com/anthropics/anthropic-sdk-go/commit/72c9d29255cb59d11b132062df00889a63dd609e))
* **api:** adds support for text_editor_20250728 tool ([be56278](https://github.com/anthropics/anthropic-sdk-go/commit/be56278e456ff5eb034852e17a4642be612e30a2))
* **api:** removed older deprecated models ([88a397a](https://github.com/anthropics/anthropic-sdk-go/commit/88a397acb01a7557fbd6852f85ece295a7c2a2b7))
* **docs:** add File Upload example ([bade71b](https://github.com/anthropics/anthropic-sdk-go/commit/bade71b64850e8fa4410c404f263d4252cdbb82d))
* update streaming error message to say 'required' not 'recommended' ([0fb3d30](https://github.com/anthropics/anthropic-sdk-go/commit/0fb3d30814f8aead1237283a994f405c1103aff2))
* update streaming error message to say 'required' not 'recommended' ([b23f6df](https://github.com/anthropics/anthropic-sdk-go/commit/b23f6df73098c6fe3aa599beb73973b699c4b2a4))


### Bug Fixes

* **client:** process custom base url ahead of time ([2165b1a](https://github.com/anthropics/anthropic-sdk-go/commit/2165b1ac1c78491be85fdc6b49c63ab027caeed6))


### Chores

* **client:** add TextEditor_20250429 tool ([20424fc](https://github.com/anthropics/anthropic-sdk-go/commit/20424fc340b4f10b208f5ba8ee2d2b4a6f9e546d))
* **internal:** version bump ([e03b3bd](https://github.com/anthropics/anthropic-sdk-go/commit/e03b3bdd13e207925a9da2b12b830ce9bb6ed88b))

## 1.6.2 (2025-07-18)

Full Changelog: [v1.6.1...v1.6.2](https://github.com/anthropics/anthropic-sdk-go/compare/v1.6.1...v1.6.2)

### Chores

* **internal:** version bump ([defc645](https://github.com/anthropics/anthropic-sdk-go/commit/defc6458496679762e07ce8dc9838335e4bd8268))

## 1.6.1 (2025-07-18)

Full Changelog: [v1.6.0...v1.6.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.6.0...v1.6.1)

### Chores

* **internal:** version bump ([459dd39](https://github.com/anthropics/anthropic-sdk-go/commit/459dd391b281273af9027a23e39b78c422dace0b))

## 1.6.0 (2025-07-18)

Full Changelog: [v1.5.0...v1.6.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.5.0...v1.6.0)

### Features

* **client:** expand max streaming buffer size ([8b206e2](https://github.com/anthropics/anthropic-sdk-go/commit/8b206e2267b83af7e9f7f56f029497bd403608fe))


### Bug Fixes

* **api:** revert change to NewToolResultBlock ([b4167e7](https://github.com/anthropics/anthropic-sdk-go/commit/b4167e7b3bb80927b3f397c0b6fb00f7340272a0))
* **client:** fix default timeout logic to match other languages ([47e47f5](https://github.com/anthropics/anthropic-sdk-go/commit/47e47f54f8bd1a58413c82137713bedf88e2d4d2))
* **tests:** make sure to build examples in scripts/lint ([69bcb13](https://github.com/anthropics/anthropic-sdk-go/commit/69bcb139fcf661bff527d345e9876c26c784befc))


### Chores

* **api:** update BetaCitationSearchResultLocation ([5d040a7](https://github.com/anthropics/anthropic-sdk-go/commit/5d040a7698b11ee059c175ce4a806509a9ae8e5b))
* **internal:** fix lint script for tests ([f54301d](https://github.com/anthropics/anthropic-sdk-go/commit/f54301d9f251fa6e409852605f2d301c50d3466d))
* **internal:** restructure things to avoid conflicts ([5f1bead](https://github.com/anthropics/anthropic-sdk-go/commit/5f1bead6fd696504d63ebbbf21c1a55c707a3df7))
* lint tests ([4a64d14](https://github.com/anthropics/anthropic-sdk-go/commit/4a64d14e7988ba0c2343d7abc65f15da41bafb24))
* lint tests in subpackages ([4ae61a6](https://github.com/anthropics/anthropic-sdk-go/commit/4ae61a601cf94e459bc431e07c9b7e25557af493))


### Documentation

* model in examples ([da9d5af](https://github.com/anthropics/anthropic-sdk-go/commit/da9d5af61544a6f25d9284ee6eee25f5d1364e8a))
* model in examples ([fe2da16](https://github.com/anthropics/anthropic-sdk-go/commit/fe2da16e4bf05ee7029b1be33059bf3a4e76c300))

## 1.5.0 (2025-07-03)

Full Changelog: [v1.4.0...v1.5.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.4.0...v1.5.0)

### Features

* add RequestID to API errors ([884f13b](https://github.com/anthropics/anthropic-sdk-go/commit/884f13b87969c94bd3ed1343c17c84e69b676de8))
* **api:** add support for Search Result Content Blocks ([1f6ab8a](https://github.com/anthropics/anthropic-sdk-go/commit/1f6ab8aa2f3a29ca92920545933fc028b4701d20))
* **api:** api update ([27a18f2](https://github.com/anthropics/anthropic-sdk-go/commit/27a18f25697da82de75d5800a9077353bb5319a6))
* **api:** manual updates ([926b094](https://github.com/anthropics/anthropic-sdk-go/commit/926b094724c0443e8c2d19fc2c885d296254c01a))
* **client:** add debug log helper ([e427bb3](https://github.com/anthropics/anthropic-sdk-go/commit/e427bb35859880729e16cca16499accc3bb19a1b))
* **client:** add escape hatch for null slice & maps ([9e3ded0](https://github.com/anthropics/anthropic-sdk-go/commit/9e3ded03652bfd8fc5e63095f0849995907537fb))
* **vertex:** support global region endpoint ([3c0b86d](https://github.com/anthropics/anthropic-sdk-go/commit/3c0b86dc60bd05d12e854b8ec0fac79418532c78))


### Bug Fixes

* **client:** deprecate BetaBase64PDFBlock in favor of BetaRequestDocumentBlock ([5d8fd96](https://github.com/anthropics/anthropic-sdk-go/commit/5d8fd9661585c1894aeb4e80670d577ab1cc3582))
* don't try to deserialize as json when ResponseBodyInto is []byte ([0e7ce7b](https://github.com/anthropics/anthropic-sdk-go/commit/0e7ce7b16f5af7afc94333cdef6958a08875a71d))
* **pagination:** check if page data is empty in GetNextPage ([d64dc0a](https://github.com/anthropics/anthropic-sdk-go/commit/d64dc0a334da95f82a665f9cef9f6a2f58f39878))


### Chores

* **api:** mark claude-3-opus-20240229 as deprecated ([1472af8](https://github.com/anthropics/anthropic-sdk-go/commit/1472af8504ae2f48b562e4122e641b9207240d30))
* **ci:** enable for pull requests ([cdb1340](https://github.com/anthropics/anthropic-sdk-go/commit/cdb134079026cfa467d5f0299ee5e551fb50628a))
* **ci:** only run for pushes and fork pull requests ([d7d44ff](https://github.com/anthropics/anthropic-sdk-go/commit/d7d44ffb621e183f611fabe3ac6f0df06d99d459))
* fix documentation of null map ([c79ab28](https://github.com/anthropics/anthropic-sdk-go/commit/c79ab28a977f1bbda336bfffdd9fdc7ee6adccaf))
* **internal:** add breaking change detection ([49a1855](https://github.com/anthropics/anthropic-sdk-go/commit/49a1855d3d3f107ea69dc6c4e28a82dd36a9e2af))


### Documentation

* simplify message creation syntax in README example ([#203](https://github.com/anthropics/anthropic-sdk-go/issues/203)) ([c4aef2e](https://github.com/anthropics/anthropic-sdk-go/commit/c4aef2e9c75a6cdfdfd8928bbc164b384051fc53))
* update models and non-beta ([a7bc60e](https://github.com/anthropics/anthropic-sdk-go/commit/a7bc60e1beb087c6cc0843e99d3d3e4b51b1859d))


### Refactors

* improve Error() method to avoid code duplication ([43651c2](https://github.com/anthropics/anthropic-sdk-go/commit/43651c2804801454d24674baf62e05fc9e27e366))

## 1.4.0 (2025-06-04)

Full Changelog: [v1.3.0...v1.4.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.3.0...v1.4.0)

### Features

* **client:** allow overriding unions ([079149c](https://github.com/anthropics/anthropic-sdk-go/commit/079149c673981891ecd35906cd610f8d4a4b69a9))


### Chores

* **internal:** codegen related update ([853ba1f](https://github.com/anthropics/anthropic-sdk-go/commit/853ba1f46d2b6c476ee04d9c061368e708cc9e18))

## 1.3.0 (2025-06-03)

Full Changelog: [v1.2.2...v1.3.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.2.2...v1.3.0)

### Features

* **client:** add support for new text_editor_20250429 tool ([b33c543](https://github.com/anthropics/anthropic-sdk-go/commit/b33c543f7dc3b74c3322b6f84c189b81f67b6154))

## 1.2.2 (2025-06-02)

Full Changelog: [v1.2.1...v1.2.2](https://github.com/anthropics/anthropic-sdk-go/compare/v1.2.1...v1.2.2)

### Bug Fixes

* **client:** access subunions properly ([f29c162](https://github.com/anthropics/anthropic-sdk-go/commit/f29c1627fe94c6371937659d02f1af7b55583d60))
* fix error ([bbc002c](https://github.com/anthropics/anthropic-sdk-go/commit/bbc002ccbbf9df681201d9b8ba806c37338c0fd3))


### Chores

* make go mod tidy continue on error ([ac184b4](https://github.com/anthropics/anthropic-sdk-go/commit/ac184b4f7afee4015d133a05ce819a8dac35be52))

## 1.2.1 (2025-05-23)

Full Changelog: [v1.2.0...v1.2.1](https://github.com/anthropics/anthropic-sdk-go/compare/v1.2.0...v1.2.1)

### Chores

* **examples:** clean up MCP example ([66f406a](https://github.com/anthropics/anthropic-sdk-go/commit/66f406a04b9756281e7716e9b635c3e3f29397fb))
* **internal:** fix release workflows ([6a0ff4c](https://github.com/anthropics/anthropic-sdk-go/commit/6a0ff4cad1c1b4ab6435df80fccd945d6ce07be7))

## 1.2.0 (2025-05-22)

Full Changelog: [v1.1.0...v1.2.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.1.0...v1.2.0)

### Features

* **api:** add claude 4 models, files API, code execution tool, MCP connector and more ([b2e5cbf](https://github.com/anthropics/anthropic-sdk-go/commit/b2e5cbffd9d05228c2c2569974a6fa260c3f46be))


### Bug Fixes

* **tests:** fix model testing for anthropic.CalculateNonStreamingTimeout ([9956842](https://github.com/anthropics/anthropic-sdk-go/commit/995684240b77284a4590b1b9ae34a85e525d1e52))

## 1.1.0 (2025-05-22)

Full Changelog: [v1.0.0...v1.1.0](https://github.com/anthropics/anthropic-sdk-go/compare/v1.0.0...v1.1.0)

### Features

* **api:** add claude 4 models, files API, code execution tool, MCP connector and more ([2740935](https://github.com/anthropics/anthropic-sdk-go/commit/2740935f444de2d46103a7c777ea75e7e214872e))


### Bug Fixes

* **tests:** fix model testing for anthropic.CalculateNonStreamingTimeout ([f1aa0a1](https://github.com/anthropics/anthropic-sdk-go/commit/f1aa0a1a32d1ca87b87a7d688daab31f2a36071c))

## 1.0.0 (2025-05-21)

Full Changelog: [v0.2.0-beta.4...v1.0.0](https://github.com/anthropics/anthropic-sdk-go/compare/v0.2.0-beta.4...v1.0.0)

### ⚠ BREAKING CHANGES

* **client:** rename variant constructors
* **client:** remove is present

### Features

* **client:** improve variant constructor names ([227c96b](https://github.com/anthropics/anthropic-sdk-go/commit/227c96bf50e14827e112c31ad0f512354477a409))
* **client:** rename variant constructors ([078fad6](https://github.com/anthropics/anthropic-sdk-go/commit/078fad6558642a20b5fb3e82186b03c2efc0ab47))


### Bug Fixes

* **client:** correctly set stream key for multipart ([f17bfe0](https://github.com/anthropics/anthropic-sdk-go/commit/f17bfe0aac0fb8228d9cad87ccca0deb7449a824))
* **client:** don't panic on marshal with extra null field ([d67a151](https://github.com/anthropics/anthropic-sdk-go/commit/d67a151a6ef0870918c5eaf84ce996cb5b1860b7))
* **client:** elide nil citations array ([09cadec](https://github.com/anthropics/anthropic-sdk-go/commit/09cadec3c076d74bda74e67c345a1aee1fdb7ce4))
* **client:** fix bug with empty tool inputs and citation deltas in Accumulate ([f4ac348](https://github.com/anthropics/anthropic-sdk-go/commit/f4ac348658fb83485d6555c63f90920599c98d99))
* **client:** increase max stream buffer size ([18a6ccf](https://github.com/anthropics/anthropic-sdk-go/commit/18a6ccf1961922a342467800c737fa000bdd254e))
* **client:** remove is present ([385d99f](https://github.com/anthropics/anthropic-sdk-go/commit/385d99fa225c755d9af737425ad2ef4d66ad5ba9))
* **client:** resolve naming collisions in union variants ([2cb6904](https://github.com/anthropics/anthropic-sdk-go/commit/2cb69048a6b583954934bc2926186564b5c74bf6))
* **client:** use scanner for streaming ([82a2840](https://github.com/anthropics/anthropic-sdk-go/commit/82a2840ce0f8aa8bd63f7697c566f437c06bb132))


### Chores

* **examples:** remove fmt ([872e055](https://github.com/anthropics/anthropic-sdk-go/commit/872e0550171942c405786c7eedb23b8270f6e8de))
* formatting ([1ce0ee8](https://github.com/anthropics/anthropic-sdk-go/commit/1ce0ee863c5df658909d81b138dc1ebedb78844a))
* improve devcontainer setup ([9021490](https://github.com/anthropics/anthropic-sdk-go/commit/90214901d77ba57901e77d6ea31aafb06c120f2c))


### Documentation

* upgrade security note to warning ([#346](https://github.com/anthropics/anthropic-sdk-go/issues/346)) ([83e70de](https://github.com/anthropics/anthropic-sdk-go/commit/83e70decfb5da14a1ecf78402302f7f0600515ea))

## 0.2.0-beta.4 (2025-05-18)

Full Changelog: [v0.2.0-beta.3...v0.2.0-beta.4](https://github.com/anthropics/anthropic-sdk-go/compare/v0.2.0-beta.3...v0.2.0-beta.4)

### ⚠ BREAKING CHANGES

* **client:** clearer array variant names
* **client:** rename resp package
* **client:** improve core function names
* **client:** improve union variant names
* **client:** improve param subunions & deduplicate types

### Features

* **api:** adds web search capabilities to the Claude API ([9ca314a](https://github.com/anthropics/anthropic-sdk-go/commit/9ca314a74998f24b5f17427698a8fa709b103581))
* **api:** extract ContentBlockDelta events into their own schemas ([#165](https://github.com/anthropics/anthropic-sdk-go/issues/165)) ([6d75486](https://github.com/anthropics/anthropic-sdk-go/commit/6d75486e9f524f5511f787181106a679e3414498))
* **api:** manual updates ([d405f97](https://github.com/anthropics/anthropic-sdk-go/commit/d405f97373cd7ae863a7400441d1d79c85f0ddd5))
* **api:** manual updates ([e1326cd](https://github.com/anthropics/anthropic-sdk-go/commit/e1326cdd756beb871e939af8be8b45fd3d5fdc9a))
* **api:** manual updates ([a92a382](https://github.com/anthropics/anthropic-sdk-go/commit/a92a382976d595dd32208109b480bf26dbbdc00f))
* **api:** manual updates ([59bd507](https://github.com/anthropics/anthropic-sdk-go/commit/59bd5071282403373ddca9333fafc9efc90a16d6))
* **client:** add dynamic streaming buffer to handle large lines ([510e099](https://github.com/anthropics/anthropic-sdk-go/commit/510e099e19fa71411502650eb387f1fee79f5d0d))
* **client:** add escape hatch to omit required param fields ([#175](https://github.com/anthropics/anthropic-sdk-go/issues/175)) ([6df8184](https://github.com/anthropics/anthropic-sdk-go/commit/6df8184947d6568260fa0bc22a89a27d10eaacd0))
* **client:** add helper method to generate constant structs ([015e8bc](https://github.com/anthropics/anthropic-sdk-go/commit/015e8bc7f74582fb5a3d69021ad3d61e96d65b36))
* **client:** add support for endpoint-specific base URLs in python ([44645c9](https://github.com/anthropics/anthropic-sdk-go/commit/44645c9fd0b883db4deeb88bfee6922ec9845ace))
* **client:** add support for reading base URL from environment variable ([835e632](https://github.com/anthropics/anthropic-sdk-go/commit/835e6326b658cd40590cd8bbed0932ab219e6d2d))
* **client:** clearer array variant names ([1fdea8f](https://github.com/anthropics/anthropic-sdk-go/commit/1fdea8f9fedc470a917d12607b3b7ebe3f0f6439))
* **client:** experimental support for unmarshalling into param structs ([94c8fa4](https://github.com/anthropics/anthropic-sdk-go/commit/94c8fa41ecb4792cb7da043bde2c0f5ddafe84b0))
* **client:** improve param subunions & deduplicate types ([8daacf6](https://github.com/anthropics/anthropic-sdk-go/commit/8daacf6866e8bc706ec29e17046e53d4ed100364))
* **client:** make response union's AsAny method type safe ([#174](https://github.com/anthropics/anthropic-sdk-go/issues/174)) ([f410ed0](https://github.com/anthropics/anthropic-sdk-go/commit/f410ed025ee57a05b0cec8d72a1cb43d30e564a6))
* **client:** rename resp package ([8e7d278](https://github.com/anthropics/anthropic-sdk-go/commit/8e7d2788e9be7b954d07de731e7b27ad2e2a9e8e))
* **client:** support custom http clients ([#177](https://github.com/anthropics/anthropic-sdk-go/issues/177)) ([ff7a793](https://github.com/anthropics/anthropic-sdk-go/commit/ff7a793b43b99dc148b30e408edfdc19e19c28b2))
* **client:** support more time formats ([af2df86](https://github.com/anthropics/anthropic-sdk-go/commit/af2df86f24acbe6b9cdcc4e055c3ff754303e0ef))
* **client:** support param struct overrides ([#167](https://github.com/anthropics/anthropic-sdk-go/issues/167)) ([e0d5eb0](https://github.com/anthropics/anthropic-sdk-go/commit/e0d5eb098c6441e99d53c6d997c7bcca460a238b))
* **client:** support unions in query and forms ([#171](https://github.com/anthropics/anthropic-sdk-go/issues/171)) ([6bf1ce3](https://github.com/anthropics/anthropic-sdk-go/commit/6bf1ce36f0155dba20afd4b63bf96c4527e2baa5))


### Bug Fixes

* **client:** clean up reader resources ([2234386](https://github.com/anthropics/anthropic-sdk-go/commit/223438673ade3be3435bebf7063fd34ddf3dfb8e))
* **client:** correctly update body in WithJSONSet ([f531c77](https://github.com/anthropics/anthropic-sdk-go/commit/f531c77c15859b1f2e61d654f4d9956cdfafa082))
* **client:** deduplicate stop reason type ([#155](https://github.com/anthropics/anthropic-sdk-go/issues/155)) ([0f985ad](https://github.com/anthropics/anthropic-sdk-go/commit/0f985ad54ef47849d7d478c84d34c7350a4349b5))
* **client:** fix bug where types occasionally wouldn't generate ([8988713](https://github.com/anthropics/anthropic-sdk-go/commit/8988713904ce73d3c82de635d98da48b98532366))
* **client:** improve core function names ([0a2777f](https://github.com/anthropics/anthropic-sdk-go/commit/0a2777fd597a5eb74bcf6b1da48a9ff1988059de))
* **client:** improve union variant names ([92718fd](https://github.com/anthropics/anthropic-sdk-go/commit/92718fd4058fd8535fd888a56f83fc2d3ec505ef))
* **client:** include path for type names in example code ([5bbe836](https://github.com/anthropics/anthropic-sdk-go/commit/5bbe83639793878aa0ea52e8ff06b1d9ee72ed7c))
* **client:** resolve issue with optional multipart files ([e2af94c](https://github.com/anthropics/anthropic-sdk-go/commit/e2af94c840a8f9da566c781fc99c57084e490ec1))
* **client:** return error on bad custom url instead of panic ([#169](https://github.com/anthropics/anthropic-sdk-go/issues/169)) ([b086b55](https://github.com/anthropics/anthropic-sdk-go/commit/b086b55f4886474282d4e2ea9ee3495cbf25ec6b))
* **client:** support multipart encoding array formats ([#170](https://github.com/anthropics/anthropic-sdk-go/issues/170)) ([611a25a](https://github.com/anthropics/anthropic-sdk-go/commit/611a25a427fc5303bb311fa4a2fec836d55b0933))
* **client:** time format encoding fix ([d589846](https://github.com/anthropics/anthropic-sdk-go/commit/d589846c1a08ad56d639d60736e2b8e190f7f2b1))
* **client:** unmarshal responses properly ([8344a1c](https://github.com/anthropics/anthropic-sdk-go/commit/8344a1c58dd497abbed8e9e689efca544256eaa8))
* **client:** unmarshal stream events into fresh memory ([#168](https://github.com/anthropics/anthropic-sdk-go/issues/168)) ([9cc1257](https://github.com/anthropics/anthropic-sdk-go/commit/9cc1257a67340e446ac415ec9ddddded24bb1f9a))
* handle empty bodies in WithJSONSet ([0bad01e](https://github.com/anthropics/anthropic-sdk-go/commit/0bad01e40a2a4b5b376ba27513d7e16d604459d9))
* **internal:** fix type changes ([d8ef353](https://github.com/anthropics/anthropic-sdk-go/commit/d8ef3531840ac1dc0541d3b1cf0015d1db29e2b6))
* **pagination:** handle errors when applying options ([2381476](https://github.com/anthropics/anthropic-sdk-go/commit/2381476e64991e781b696890c98f78001e256b3b))


### Chores

* **ci:** add timeout thresholds for CI jobs ([335e9f0](https://github.com/anthropics/anthropic-sdk-go/commit/335e9f0af2275f1af21aa7062afb50bee81771b6))
* **ci:** only use depot for staging repos ([6818451](https://github.com/anthropics/anthropic-sdk-go/commit/68184515143aa1e4473208f794fa593668c94df4))
* **ci:** run on more branches and use depot runners ([b0ca09d](https://github.com/anthropics/anthropic-sdk-go/commit/b0ca09d1d39a8de390c47be804847a7647ca3c67))
* **client:** use new opt conversion ([#184](https://github.com/anthropics/anthropic-sdk-go/issues/184)) ([58dc74f](https://github.com/anthropics/anthropic-sdk-go/commit/58dc74f951aa6a0eb4355a0213c8695bfa7cb0ed))
* **docs:** doc improvements ([#173](https://github.com/anthropics/anthropic-sdk-go/issues/173)) ([aebe8f6](https://github.com/anthropics/anthropic-sdk-go/commit/aebe8f68afa3de4460cda6e4032c7859e13cda81))
* **docs:** document pre-request options ([8f5eb18](https://github.com/anthropics/anthropic-sdk-go/commit/8f5eb188146bd46ba990558a7e2348c8697d6405))
* **docs:** readme improvements ([#176](https://github.com/anthropics/anthropic-sdk-go/issues/176)) ([b5769ff](https://github.com/anthropics/anthropic-sdk-go/commit/b5769ffcf5ef5345659ae848b875227718ea2425))
* **docs:** update file uploads in README ([#166](https://github.com/anthropics/anthropic-sdk-go/issues/166)) ([a4a36bf](https://github.com/anthropics/anthropic-sdk-go/commit/a4a36bfbefa5a166774c23d8c5428fb55c1b4abe))
* **docs:** update respjson package name ([28910b5](https://github.com/anthropics/anthropic-sdk-go/commit/28910b57821cab670561a25bee413375187ed747))
* **internal:** expand CI branch coverage ([#178](https://github.com/anthropics/anthropic-sdk-go/issues/178)) ([900e2df](https://github.com/anthropics/anthropic-sdk-go/commit/900e2df3eb2d3e1309d85fdcf807998f701bea8a))
* **internal:** reduce CI branch coverage ([343f6c6](https://github.com/anthropics/anthropic-sdk-go/commit/343f6c6c295dc3d39f65aae481bc10969dbb5694))
* **internal:** remove CI condition ([#160](https://github.com/anthropics/anthropic-sdk-go/issues/160)) ([adfa1e2](https://github.com/anthropics/anthropic-sdk-go/commit/adfa1e2e349842aa88262af70b209d1a59dbb419))
* **internal:** update config ([#157](https://github.com/anthropics/anthropic-sdk-go/issues/157)) ([46f0194](https://github.com/anthropics/anthropic-sdk-go/commit/46f019497bd9533390c4b9f0ebee6863263ce009))
* **readme:** improve formatting ([66be9bb](https://github.com/anthropics/anthropic-sdk-go/commit/66be9bbb17ccc9d878e79b3c39605da3e2846297))


### Documentation

* remove or fix invalid readme examples ([142576c](https://github.com/anthropics/anthropic-sdk-go/commit/142576c73b4dab5b84a2bf2481506ad642ad31cc))
* update documentation links to be more uniform ([457122b](https://github.com/anthropics/anthropic-sdk-go/commit/457122b79646dc17fa8752c98dbf4991edffc548))

## 0.2.0-beta.3 (2025-03-27)

Full Changelog: [v0.2.0-beta.2...v0.2.0-beta.3](https://github.com/anthropics/anthropic-sdk-go/compare/v0.2.0-beta.2...v0.2.0-beta.3)

### Chores

* add hash of OpenAPI spec/config inputs to .stats.yml ([#154](https://github.com/anthropics/anthropic-sdk-go/issues/154)) ([76b91b5](https://github.com/anthropics/anthropic-sdk-go/commit/76b91b56fbf42fe8982e7b861885db179b1bdcc5))
* fix typos ([#152](https://github.com/anthropics/anthropic-sdk-go/issues/152)) ([1cf6a6a](https://github.com/anthropics/anthropic-sdk-go/commit/1cf6a6ae25231b88d2eedbe0758f1281cbe439d8))

## 0.2.0-beta.2 (2025-03-25)

Full Changelog: [v0.2.0-beta.1...v0.2.0-beta.2](https://github.com/anthropics/anthropic-sdk-go/compare/v0.2.0-beta.1...v0.2.0-beta.2)

### Bug Fixes

* **client:** use raw json for tool input ([1013c2b](https://github.com/anthropics/anthropic-sdk-go/commit/1013c2bdb87a27d2420dbe0dcadc57d1fe3589f2))


### Chores

* add request options to client tests ([#150](https://github.com/anthropics/anthropic-sdk-go/issues/150)) ([7c70ae1](https://github.com/anthropics/anthropic-sdk-go/commit/7c70ae134a345aff775694abcad255c76e7dfcba))

## 0.2.0-beta.1 (2025-03-25)

Full Changelog: [v0.2.0-alpha.13...v0.2.0-beta.1](https://github.com/anthropics/anthropic-sdk-go/compare/v0.2.0-alpha.13...v0.2.0-beta.1)

### ⚠ BREAKING CHANGES

* **api:** migrate to v2

### Features

* add SKIP_BREW env var to ./scripts/bootstrap ([#137](https://github.com/anthropics/anthropic-sdk-go/issues/137)) ([4057111](https://github.com/anthropics/anthropic-sdk-go/commit/40571110129d5c66f171ead36f5d725663262bc4))
* **api:** migrate to v2 ([fcd95eb](https://github.com/anthropics/anthropic-sdk-go/commit/fcd95eb8f45d0ffedcd1e47cd0879d7e66783540))
* **client:** accept RFC6838 JSON content types ([#139](https://github.com/anthropics/anthropic-sdk-go/issues/139)) ([78d17cd](https://github.com/anthropics/anthropic-sdk-go/commit/78d17cd4122893ba62b1e14714a1da004c128344))
* **client:** allow custom baseurls without trailing slash ([#135](https://github.com/anthropics/anthropic-sdk-go/issues/135)) ([9b30fce](https://github.com/anthropics/anthropic-sdk-go/commit/9b30fce0a71a35910315e02cd3a2f2afc1fd7962))
* **client:** improve default client options support ([07f82a6](https://github.com/anthropics/anthropic-sdk-go/commit/07f82a6f9e07bf9aadf4ca150287887cb9e75bc4))
* **client:** improve default client options support ([#142](https://github.com/anthropics/anthropic-sdk-go/issues/142)) ([f261355](https://github.com/anthropics/anthropic-sdk-go/commit/f261355e497748bcb112eecb67a95d7c7c5075c0))
* **client:** support v2 ([#147](https://github.com/anthropics/anthropic-sdk-go/issues/147)) ([6b3af98](https://github.com/anthropics/anthropic-sdk-go/commit/6b3af98e02a9b6126bd715d43f83b8adf8b861e8))


### Chores

* **docs:** clarify breaking changes ([#146](https://github.com/anthropics/anthropic-sdk-go/issues/146)) ([a2586b4](https://github.com/anthropics/anthropic-sdk-go/commit/a2586b4beb2b9a0ad252e90223fbb471e6c25bc1))
* **internal:** codegen metadata ([ce0eca2](https://github.com/anthropics/anthropic-sdk-go/commit/ce0eca25c6a83fca9ececccb41faf04e74566e2d))
* **internal:** remove extra empty newlines ([#143](https://github.com/anthropics/anthropic-sdk-go/issues/143)) ([2ed1584](https://github.com/anthropics/anthropic-sdk-go/commit/2ed1584c7d80fddf2ef5143eabbd33b8f1a4603d))


### Refactors

* tidy up dependencies ([#140](https://github.com/anthropics/anthropic-sdk-go/issues/140)) ([289cc1b](https://github.com/anthropics/anthropic-sdk-go/commit/289cc1b007094421305dfc4ef01ae68bb2d50ee5))
