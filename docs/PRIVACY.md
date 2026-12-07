# Quantum Runtime privacy and data-flow contract

Quantum Runtime is self-hostable infrastructure, not an end-user account or chat-history service. A deployment's operator must determine its controller/processor role and actual data flows. The software distributor is not automatically the controller of an independent deployment.

## Implemented processing boundaries

| Path | Current source behavior / disclosure |
| --- | --- |
| Inference | Compatibility chat, generation and embedding requests can contain personal or confidential content, images or documents where supported. Runtime forwards requests to the configured Ollama adapter or translates supported requests for llama-server. The selected engine processes prompts and returns responses; streaming does not guarantee that the backend avoids storage. |
| Network | Default listener 127.0.0.1:11450; default Ollama 127.0.0.1:11434 and llama.cpp 127.0.0.1:8080. Config permits HTTP(S) backend URLs; non-loopback listener requires a bearer token. A remote backend, proxy environment or redirect can change the data destination. Validate actual backend, HTTPS and proxy/redirect behavior; do not claim all deployments are local. |
| Authentication | Runtime bearer token, Cookie and listed forwarding headers are stripped on the Ollama request path. Backend-specific llama.cpp API credentials are separate. No end-user identity or account model is supplied by the shared Runtime token. Client apps need their own authentication and authorization. |
| Logs | Runtime access logs contain generated request ID, method, URL path, status and elapsed time. The ordinary access log does not include body, query or authorization headers. Error logs can include upstream errors; URL paths, backend errors, reverse proxies, journal, engine debug and crash traces require separate review. Never put personal content or credentials in URLs. |
| Metadata | Health/readiness, runtime identity, model registry, deployment admission, resource/CPU/accelerator discovery, calibration and placement can reveal service and host information. Protect non-public metadata according to actual sensitivity; do not expose raw inspection output unnecessarily. |
| Model operations | Mutation routes are off by default. When explicitly enabled, operations may contact model sources, fetch artifacts or persist models. Check actual provider, credentials, licenses and network destinations. |
| Storage | Runtime is not the application memory or RAG database. Prompts can be present in process memory, active backend context and backend caches. Actual engine retention, journals, proxy logs, swap, dumps, backup and model lifecycle are deployment-specific. The current source alone is not evidence that no personal data is retained. |

## Operator acceptance

- Identify caller applications, backend endpoints and remote providers; inspect actual request data, recipients, TLS, redirects and proxy variables, provider contracts, data locations, retention and training policy. Default loopback does not establish a remote provider's behavior.
- Set minimum necessary access, request limits, log retention and redaction, disable unneeded mutations, protect credentials and host inspection. Do not send secrets as query strings or arbitrary request headers. Check backend and proxy logs with synthetic markers; never use real sensitive prompts in tests.
- Inventory memory/cache behavior, any persistent files, model artifacts and backups. Determine how applications and operators handle access, restriction and deletion requests, including any external backend records.
- Determine appropriate lawful bases, special categories, processors, transfers and safeguards, data protection impact assessment where applicable, and inform end users in the calling application before data transfer. The service guide is not an end-user GDPR notice.
- Keep existing default bind, mutation and authentication tests. Test credential stripping and ordinary access-log minimization, while separately reviewing error/remote transport behavior. No weakening of security gates.

Source references: internal/config/config.go, internal/httpapi/server.go, internal/ollama/proxy.go, internal/llamacpp/client.go, internal/resourcecontrol/manager.go, docs/SECURITY.md and docs/API.md.

Law: https://eur-lex.europa.eu/eli/reg/2016/679/oj
