# Microcore Registry SDK

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Microcore Registry SDK provides reusable Go packages for integrating services with the Microcore Registry.

## Features

- Service registration
  - Simplify service instance registration with the Microcore Registry
  - Provide a reusable client for registration and heartbeat operations
- Registry context
  - Manage the context of the current request
  - Store service, namespace, resource, and action metadata
  - Provide a consistent API for accessing Registry context
- gRPC integration
  - Automatically identify the current request through a gRPC interceptor
  - Extract Registry metadata from incoming gRPC calls
- Messaging integration
  - Propagate and resolve Registry context through messaging middleware
  - Maintain consistent request metadata across message processing

## Documentation

[https://microcore.dev/services/registry/sdk](https://microcore.dev/services/registry/sdk)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore