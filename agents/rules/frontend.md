---
paths:
  - frontend/**
---

# Frontend Rules

## General Rules

- Use React with TypeScript.

- Mobile first design.

## Architecture

- Use Package by Feature (organizing by business feature) as the base.
- Introduce Clean Architecture layers only to features that become complex.

### Single Responsibility per File

- You should be able to describe the file's role in a single sentence.

- If a file becomes bloated, split it along the boundaries of responsibilities.

### Feature Boundaries

- Do not query tables belonging to other features directly; go through the service functions of the owning feature.

- Do not write business logic or queries directly in controllers; simply call service functions.

### Separation of Side Effects (Functional Core / Imperative Shell)

- Consolidate business decisions, calculations, and data transformations into pure functions (Functional Core).

- Push DB I/O, external API calls, time/random number generation, and environment variable access to a thin outer layer, keeping it focused on executing the results returned by the Core (Imperative Shell).

- The goal is to maintain complex logic in a form that can be tested without external dependencies.

### Examples

#### Stage 1 Structure (Feature-Based)
```
frontend/
|-- src/
|   |-- features/
|   |   |-- cart/
|   |   |   |-- CartList.tsx
|   |   |   |-- useCart.ts
|   |   |   |-- index.ts
|   |   |-- product/
|   |   |   |-- ProductCard.tsx
|   |   |   |-- useProduct.ts
|   |   |   |-- index.ts
|   |   |-- user/
|   |   |   |-- UserProfile.tsx
|   |   |   |-- useUser.ts
|   |   |   |-- index.ts
|   |-- components/ui/          # Shared UI (Button, etc.)
|   |-- App.tsx
```

#### Stage 2: Organize by Role Within Features
```
frontend/
|-- src/features/
|   ├── cart/
|   |   ├── components/          # UI components
│   │   ├── CartList.tsx
│   │   └── CartItem.tsx
|   |   ├── hooks/               # Custom hooks
│   │   |   ├── useCart.ts
│   │   |   └── useDiscount.ts
│   ├── utils/               # Utility functions
│   │   |   └── calculateTotal.ts
│   │   |-- types/               # TypeScript type definitions
│   │   |   └── index.ts
│   └── index.ts
|-- product/
│   ├── components/
│   ├── hooks/
│   ├── utils/
│   ├── types/
│   └── index.ts
└── user/
    └── ...
```

#### Stage 3: Introducing Clean Architecture Layers
```
frontend/
|-- src/features/
|   ├── cart/
|   |   ├── types/               # Type definitions only
|   |   |   └── index.ts
|   |   ├── domain/              # Business logic (pure functions)
|   |   |   └── priceCalculation.ts
|   |   ├── useCases/            # Use cases (operation units like "add to cart")
|   |   |   └── applyDiscount.ts
|   |   ├── infrastructure/      # External system integration (API, etc.)
|   |   |   └── cartRepository.ts
|   |   ├── hooks/               # React hooks
|   |   |   └── useCart.ts
|   |   ├── components/          # UI components
|   |   |   └── CartList.tsx
|   |   └── index.ts
|   |-- ...
```

## React Rules

- Use arrow function components instead of class components.