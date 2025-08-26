# CNOC Operational Procedures

**Purpose**: Production operations and deployment documentation for the CNOC system.

**Scope**: Deployment procedures, runbooks, operational monitoring, and maintenance protocols.

## Directory Structure

### [project-management/](./project-management/) - Project Management Documentation
**Purpose**: Consolidated project management procedures, coordination protocols, and historical planning documentation.

**Contents**:
- Active operational procedures extracted from historical archive
- FORGE Symphony orchestration workflows
- ruv-swarm coordination patterns and topology selection
- Agent coordination protocols and handoff procedures
- Quality gates and evidence collection standards

### [runbooks/](./runbooks/) - Operational Runbooks
**Purpose**: Step-by-step operational procedures for system management.

**Contents**:
- System startup and shutdown procedures
- Monitoring and alerting configuration
- Incident response protocols
- Maintenance and backup procedures
- Performance optimization guides

### [deployment/](./deployment/) - Deployment Procedures
**Purpose**: GitOps workflows and deployment automation.

**Contents**:
- HOSS bootable ISO deployment procedures
- Kubernetes cluster setup and configuration
- ArgoCD GitOps workflow documentation
- Environment management (dev/staging/production)
- Rollback and disaster recovery procedures

## Consolidation Notes

This operational documentation section consolidates:

### From Historical Archive (~50 project management files)
- Project planning and coordination documentation
- FORGE methodology implementation guides
- Agent orchestration and coordination patterns
- Quality assurance and evidence collection procedures
- Historical planning context preserved strategically

### Active Operational Procedures
- Current deployment workflows
- Live system monitoring procedures
- Performance optimization guidelines
- Incident response and troubleshooting guides

## Usage

### For Operations Teams
1. Start with [runbooks/](./runbooks/) for immediate operational needs
2. Reference [deployment/](./deployment/) for system deployment and updates
3. Use [project-management/](./project-management/) for coordination procedures

### For Development Teams  
1. Review [project-management/](./project-management/) for FORGE workflows
2. Follow deployment procedures in [deployment/](./deployment/)
3. Reference operational constraints from [runbooks/](./runbooks/)

### For Leadership
1. Review project coordination in [project-management/](./project-management/)
2. Monitor operational metrics through [runbooks/](./runbooks/) procedures
3. Track deployment success via [deployment/](./deployment/) workflows

---

**🤖 Generated with Claude Code - Operations Documentation Framework**  
*Consolidating 50+ project management and operational files from archive*  
*Strategic preservation of operational knowledge and procedures*