# Investigation Plan

## Phase 1: Architecture Assessment
- [ ] Verify Clean Architecture boundaries (Domain layer independence)
- [ ] Check API contract between frontend and backend
- [ ] Validate data flow patterns

## Phase 2: MOEX Documentation Analysis
- [ ] Fetch MOEX API reference
- [ ] Identify all available endpoints and data structures
- [ ] Map MOEX data to portfolio domain models

## Phase 3: Backend Codebase Understanding
- [ ] Analyze GORM models and their DB schema
- [ ] Review use cases and their responsibilities
- [ ] Verify repository implementations
- [ ] Check external API client implementations (MOEX, Binance)

## Phase 4: Frontend Codebase Understanding
- [ ] Analyze React components and their data requirements
- [ ] Check API client usage patterns
- [ ] Verify how frontend consumes backend data
- [ ] Identify any business logic in frontend (VIOLATION?)

## Phase 5: Compatibility Verification
- [ ] Verify API endpoints match frontend expectations
- [ ] Check data type compatibility
- [ ] Validate error handling consistency

## Phase 6: Missing Tools & Diagrams Analysis
- [ ] Identify required visualization tools
- [ ] Propose architecture/diagram improvements
- [ ] List missing monitoring/alerting tools

## Phase 7: Business Logic Location Audit
- [ ] Identify all business logic in frontend
- [ ] Propose backend endpoints for moving logic
- [ ] Design proper separation of concerns
