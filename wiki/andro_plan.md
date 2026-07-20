# Project Andro -- Milestone 1 Development Plan

## Objective

Build the first usable version of **Andro**, a mobile-first personal AI
assistant capable of: - Opening through the app - Greeting the user -
Accepting text and voice input - Responding conversationally - Speaking
its responses

This milestone intentionally excludes automation, device control,
location sharing, long-term memory, and local LLMs.

------------------------------------------------------------------------

## Phase 0 -- Project Setup (1 Day)

### Goal

Create a solid foundation.

### Deliverables

-   Git repository
-   Flutter project
-   Go backend
-   Project structure
-   Environment configuration
-   README
-   Version `v0.1.0`

### Expected Result

    Flutter App ↔ Backend

    Hello World

------------------------------------------------------------------------

## Phase 1 -- Backend Ready (1--2 Days)

### Goal

Build a clean backend before introducing AI.

### Endpoints

-   `GET /health`
-   `POST /chat`

### Initial Flow

    User
     ↓
    Backend
     ↓
    Dummy Response

Example:

**User** \> Hello

**Backend** \> Hello, I am Andro.

------------------------------------------------------------------------

## Phase 2 -- Flutter UI (2 Days)

### Goal

Design the chat experience.

### Screens

-   Splash Screen
-   Chat Screen
-   Settings (Optional)

### Initial UI

    Andro

    Good Evening.
    What can I help you with today?

    _________________________

    Type here...

No AI yet---only the interface.

------------------------------------------------------------------------

## Phase 3 -- Connect Everything (1 Day)

### Goal

Connect Flutter with the backend.

Flow:

    Flutter
     ↓
    Backend
     ↓
    Response

Typing a message should now receive a response from the backend.

------------------------------------------------------------------------

## Phase 4 -- AI Integration (2 Days)

Replace the dummy response with an AI-generated response.

Previous:

    Dummy Response

New:

    AI Response

The Flutter application should remain unchanged.

------------------------------------------------------------------------

## Phase 5 -- Greeting System (1 Day)

### Goal

Give Andro a personality.

Examples: - Good Morning - Good Afternoon - Good Evening - Welcome
back - Working late? - Ready to build?

------------------------------------------------------------------------

## Phase 6 -- Voice Input (2--3 Days)

### Goal

Speech-to-text.

Flow: - Tap microphone - Speak - Convert speech to text - Send message

No wake word in this milestone.

------------------------------------------------------------------------

## Phase 7 -- Voice Output (1 Day)

### Goal

Text-to-speech.

Flow: - AI generates response - Phone speaks the response aloud

------------------------------------------------------------------------

## Phase 8 -- Polish

### Improvements

-   Typing animation
-   Thinking indicator
-   Smooth scrolling
-   Dark theme
-   App icon
-   Version number

------------------------------------------------------------------------

# Milestone 1 Complete

## Features

-   Beautiful Flutter application
-   Go backend
-   AI conversation
-   Voice input
-   Voice output
-   Greeting system
-   Current session chat history

------------------------------------------------------------------------

# Out of Scope

The following are intentionally postponed: - Wake phrase ("Hey Andro") -
Background listening - Device automation - Location sharing -
Bluetooth/LAN communication - Long-term memory - Local LLM - Vision -
Tool execution

------------------------------------------------------------------------

# Development Principle

At the end of every phase, ask:

> **Can I demo this to someone?**

Examples: - Phase 1: "Look, my backend responds." - Phase 2: "Look,
Andro has a clean interface." - Phase 4: "Look, I can chat with
Andro." - Phase 7: "Look, Andro talks back."

Each phase should leave the project in a usable, demonstrable state.
