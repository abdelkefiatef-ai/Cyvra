# Cyvra Platform Architecture

## Overview

Cyvra is a Zero-Agent Security Posture Verification Platform that correlates 
multiple data sources to identify configuration drift and attack paths without 
deploying endpoint agents.

## Core Principles

1. **Zero-Agent Deployment**: No software installed on customer endpoints
2. **Deterministic Core**: All pathfinding and verification is code-based, not AI
3. **AI at the Edge**: LLMs only for explanation and prioritization, not decisions
4. **Audit Everything**: All actions logged for compliance and debugging

## Component Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Customer Environment                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                  │
│  │   EDR    │  │    AD    │  │ Network  │                  │
│  │  (API)   │  │  (LDAP)  │  │(Handshake)│                 │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                  │
│       │             │              │                        │
│       └─────────────┴──────────────┘                        │
│                     │                                        │
│              ┌──────▼──────┐                                │
│              │ Cyvra Umpire │ (On-Prem Appliance)           │
│              │  (Go + Python)│                               │
│              └──────┬──────┘                                │
│                     │ mTLS                                   │
└─────────────────────┼────────────────────────────────────────┘
                      │
              ┌───────▼───────┐
              │  Cyvra Cloud  │
              │   (Dashboard) │
              └───────────────┘
```

## Data Flow

1. **Ingestion**: Umpire polls EDR, AD, Network APIs
2. **Correlation**: Facts stored in Neo4j with confidence scores
3. **Conflict Detection**: Graph queries identify Ghost Policies
4. **AI Debate**: CrewAI analyzes conflicts (local Ollama)
5. **Human Review**: Dashboard presents validated findings
6. **Remediation**: Approved templates executed via SOAR/EDR

## Security Boundaries

| Component | Data Access | Execution Rights |
|-----------|-------------|------------------|
| Umpire    | Read-only APIs | Local graph only |
| Swarm     | Graph facts only | No external calls |
| Dashboard | Aggregated data | User actions only |

## Confidence Scoring

| Source | Base Score | Limitation |
|--------|------------|------------|
| Network Handshake | 0.95 | None |
| EDR API | 0.85 | Policy intent only |
| GPO Parse | 0.60 | Application unknown |
| NetFlow | 0.75 | Sampling limitations |

## Deployment Models

1. **Single Tenant**: Dedicated Umpire per customer
2. **Air-Gapped**: Full offline deployment option
3. **Cloud-Managed**: Umpire reports to Cyvra SaaS
