# CNOC CLEANUP PROJECT - Task 4.1b: Archival Inventory

## Files to be Archived

### 1. Disabled Features (17 files) → archive/disabled-features/
- /home/ubuntu/cc/cnoc/internal/application/services/repository_sync_service_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/gitops_repository_application_service_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/gitops_sync_workflow_service_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/gitops_repository_application_service.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/git_repository_service_impl.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/git_credential_storage_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/kubernetes_service_impl.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/gitops_workflow_orchestrator_impl.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/drift_detection_service_impl.go.disabled
- /home/ubuntu/cc/cnoc/internal/application/services/configuration_validator_impl.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/events/event_orchestrator.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/test_data_integration_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/real_test_data_parser.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/kubernetes_integration_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/missing_crd_generator.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/integration_contract_test.go.disabled
- /home/ubuntu/cc/cnoc/internal/domain/git_repository_service_validation.go.disabled

### 2. Development Evidence Files → archive/development-evidence/
- /home/ubuntu/cc/cnoc/internal/domain/FORGE_GREEN_PHASE_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/domain/FORGE_RED_PHASE_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/domain/GREEN_PHASE_SUCCESS_CRITERIA.md
- /home/ubuntu/cc/cnoc/internal/application/services/GREEN_PHASE_SUCCESS_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/web/FORGE_INTEGRATION_TEST_COMPLETION_REPORT.md
- /home/ubuntu/cc/cnoc/internal/web/FORGE_DRIFT_DETECTION_COMPLETE_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/web/FORGE_DRIFT_DETECTION_RED_PHASE_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/web/FORGE_RED_PHASE_EVIDENCE.md
- /home/ubuntu/cc/cnoc/internal/web/GREEN_PHASE_SUCCESS_CRITERIA.md
- /home/ubuntu/cc/cnoc/internal/web/test_evidence/forge_template_path_resolution_evidence.md
- /home/ubuntu/cc/cnoc/internal/web/test_evidence/green_phase_template_path_success_criteria.md
- /home/ubuntu/cc/cnoc/forge_green_phase_evidence.md
- /home/ubuntu/cc/cnoc/FORGE_GREEN_PHASE_COMPLETION_REPORT.md
- /home/ubuntu/cc/cnoc/FORGE_GREEN_PHASE_SUCCESS_EVIDENCE.md

### 3. Large Test Infrastructure Files (>1000 lines) → archive/test-suites/
- /home/ubuntu/cc/cnoc/internal/application/services/git_repository_service_test.go (1847 lines)
- /home/ubuntu/cc/cnoc/validation/hnp_feature_parity_test.go (1496 lines)
- /home/ubuntu/cc/cnoc/internal/application/services/kubernetes_service_test.go (1473 lines)

## Archive Structure
```
archive/
├── disabled-features/
│   └── internal/
│       ├── application/services/
│       └── domain/
│           └── events/
├── development-evidence/
│   ├── forge-phase-evidence/
│   ├── green-phase-success/
│   └── root-level-evidence/
└── test-suites/
    ├── large-integration-tests/
    └── validation-tests/
```

## Safety Verification
Before archival:
- [ ] Verify CNOC builds successfully
- [ ] Verify CNOC runs without errors
- [ ] Confirm no active imports reference these files

After each archival step:
- [ ] Test CNOC build
- [ ] Test CNOC runtime functionality
- [ ] Verify no broken imports

## Expected Results
- 31+ files moved to appropriate archive locations
- Clean separation between active and archived code
- Preserved directory structure in archive
- All essential CNOC functionality intact