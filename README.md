# Secure File Storage and Sharing System

**University of California, Berkeley | CS 161: Computer Security | Fall 2026**

A secure file storage and sharing system developed in Go, designed to protect user data against untrusted storage infrastructure and unauthorized access.

## Project Overview

This project explores the application of cryptographic primitives and security principles to the design of a secure multi-user file management system.

## Key Features

- User registration and authentication
- Encrypted file storage and retrieval
- Efficient file appending
- Secure file sharing through invitations
- Access control and permission management
- File access revocation
- Data confidentiality and integrity
- Detection of unauthorized data modification

## Technologies & Technical Skills

- **Language:** Go (Golang)
- **Cryptography:** Symmetric and asymmetric encryption, hashing, digital signatures, message authentication
- **Computer Security:** Authentication, authorization, key management, threat modeling
- **Software Engineering:** Backend development, automated testing, modular design
- **Tools:** Git, GitHub, Go Modules

## Repository Structure

| File or Directory | Description |
|---|---|
| [client](./client) | Core secure file-sharing implementation |
| [client_test](./client_test) | Integration and security testing |
| go.mod | Go module configuration |
| go.sum | Dependency verification |
| CHANGELOG.md | Course-provided project change history |

## Testing

To run the automated test suite:

    cd client_test
    go test -v

The test suite evaluates the functionality and security properties of the implementation.

## Course Documentation

[CS 161 Project 2 Specification](https://cs161.org/proj2/)

## Development History

This repository preserves the original Git commit history and contributor attribution from the UC Berkeley CS 161 coursework repository.

## Academic Integrity

This private repository is maintained for personal reference and authorized professional review.

Course-provided starter code and instructional materials remain attributable to their original authors. Assignment solutions must not be made public or distributed without authorization.

## Author

**Asher Colman**

Data Science, University of California, Berkeley

Domain Emphasis: Economics

[LinkedIn](https://www.linkedin.com/in/ashercolman/) | [GitHub](https://github.com/AsherColman)