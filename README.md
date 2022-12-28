# mls

# MLS - Modular Liquid Staking

Created: November 5, 2022 11:38 AM
ETA Completion Date: November 20, 2022
Last Edited Time: December 28, 2022 11:57 AM
Status: In Progress
Type: Technical Spec

## Purpose

There are hundreds of projects that we can launch liquid staking for. MLS is a modular liquid staking SDK to make creating liquid staking services easier

## Goals / Deliverables

- Create a modular framework that allows us to create new products without replicating old work.
- Make updates to the central SDK backward-compatible so we do not need to re-update previous liquid staking backends when making new changes to the general framework.
- Implement the initial basic modules (interacting with the main EVM chain, logging, and an alerting system)
- Documentation on the SDK

## Non-Goals

- Implement the liquid staking backends using this SDK (new projects)
- Implement chain-specific modules.

## Architecture

### Constants (Assumptions):

- MLS assumes that the main contract is the same (for rebasing functions)
- Assumes that $rebaseFactor=\frac{stakedBalance}{contractUnderlying}$, and $stakedBalance=nodeBalance+pendingMints-pendingBurns$

```mermaid
sequenceDiagram
CLI->>MLS: initiates main loop with config
MLS->>Minter: Calls "get_mints()" and "confirm_mints()"
Minter->>MLS: Updates the internal state of MLS
MLS->>Burner: Calls "get_burns()" and "get_burns()"
Burner->>MLS: Updates the internal state of MLS
MLS->>Balance Tracker: Calls "get_balances()" which gets the total balance of MLS tracked nodes
MLS->>MLS: Initiates rebase transaction and continues main loop

```
