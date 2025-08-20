# Claude Code Configuration - CNOC Production System

## 🎯 Project: CNOC (Cloud NetOps Command)
**FORGE Methodology: Formal Operations with Rigorous Guaranteed Engineering**
**Architecture: Cloud-Native GitOps + Kubernetes CRD Management**

## 🚀 CRITICAL: Go Development Workflow
**EVERY code change MUST:**
1. Edit Go code → `go run ./cmd/cnoc` → Test at http://localhost:8080
2. CNOC runs as standalone Go binary - changes visible immediately
3. NO task complete without: compilation + live API verification

## REQUIRED:
- COMMIT FILE CHANGES FREQUENTLY PER GIT BEST PRACTICES
- UPDATE RELATED GITHUB ISSUES WITH EVERY COMMIT
- ALL AGENTS HAVE ACCESS TO GH CLI UTILITY TO SIMPLIFY INTERACTIONS WITH GITHUB SERVICES INCLUDING ISSUE TICKETS
- TESTS THAT VALIDATE FULL FUNCTIONALITY MUST BE WRITTEN BEFORE ANY CODE CHANGES
- ALL CODE CHANGES MUST BE MADE USING TDD (Test-Driven Development) PROCESS ACCORDING TO FORGE SYMPHONY REQUIREMENTS
- PASSING VALIDATION TESTS ARE MANDATORY FOR ALL CODE CHANGES

## ⚡ Parallel Execution (MANDATORY)
- **ONE message = ALL operations** (never sequential)
- Batch: TodoWrite, Read/Write, Bash commands, MCP tools
- ruv-swarm coordinates, Claude Code executes

## 🧠 FORGE Symphony Agent Orchestration

### Hive Queen Coordination Protocol
**Primary Orchestrator**: coordination-orchestrator
**Process Routing Decision Matrix**:

#### Test-First Development Tasks (MANDATORY)
```yaml
Task_Types_Requiring_TDD_Process:
  - go_implementation: testing-validation-engineer → implementation-specialist
  - api_endpoints: testing-validation-engineer → implementation-specialist  
  - domain_models: testing-validation-engineer → implementation-specialist
  - kubernetes_integration: testing-validation-engineer → implementation-specialist
  - web_components: testing-validation-engineer → implementation-specialist
```

#### FORGE Symphony Movements
```yaml
Movement_1_Domain_Analysis: model-driven-architect + testing-validation-engineer
Movement_2_API_Contracts: contract-first-api-designer + testing-validation-engineer
Movement_3_Test_First: testing-validation-engineer → comprehensive test creation
Movement_4_Implementation: implementation-specialist → make tests pass
Movement_5_K8s_Deployment: infrastructure-deployment-specialist + kubernetes-gitops-specialist
```

### FORGE Agent Pool (10 Core Specialists)
```
Strategic: coordination-orchestrator (FORGE conductor), research-analysis-specialist
Validation: testing-validation-engineer (SDET), implementation-specialist (TDD)
Modeling: model-driven-architect, contract-first-api-designer
Specialized: go-development-specialist, kubernetes-gitops-specialist,
             infrastructure-deployment-specialist, quality-performance-specialist
```

## 🔄 Memory-Enhanced Context Injection + Test-First Routing

### Context Triggers (Enhanced with Test-First Detection)
```yaml
File_Pattern_Triggers:
  "*/tests/*|*_test.go": [testing_patterns.md] + test_first_enforcement
  "*/domain/*": [domain_modeling.md] + mdd_validation
  "*/api/*|*/controllers/*": [api_design.md] + test_first_enforcement
  "*/k8s/*|*/kubernetes/*": [kubernetes_integration.md]
  
Task_Type_Triggers:
  go_implementation: [testing_patterns.md] + MANDATORY_test_first_process
  testing: [testing_patterns.md] + evidence_based_validation
  domain_modeling: [domain_modeling.md] + mdd_validation
  api_design: [api_design.md] + contract_first_validation
```

### Orchestration Decision Logic
- **Adaptive loading**: Contexts triggered by file patterns/task types
- **Success patterns**: Memory-driven context effectiveness scoring (94% domain modeling, 92% API design)
- **Quality gates**: Enhanced MDD validation + Test-First enforcement with 98% automation
- **Process routing**: Automated agent selection based on task analysis and memory patterns

## 📋 FORGE Symphony Process Flow

### FORGE Movement Progression
1. **Domain Analysis** → model-driven-architect → bounded contexts + stakeholder validation
2. **API Contracts** → contract-first-api-designer → OpenAPI/REST + validation + client generation  
3. **Test Creation** → testing-validation-engineer → comprehensive Go tests with red-green-refactor validation
4. **Go Implementation** → implementation-specialist → make tests pass (test integrity protected)
5. **Quality Validation** → quality-performance-specialist → multi-layer + evidence-based validation
6. **Cloud Deployment** → infrastructure-deployment-specialist + kubernetes-gitops-specialist → K8s + monitoring

### Critical Process Routing Rules
- **ANY Go implementation task** → MUST route through testing-validation-engineer FIRST
- **Test modification requests** → BLOCKED (test integrity protection)
- **Evidence-based completion** → quantitative metrics required for ALL phases
- **Memory-driven optimization** → success patterns stored and reused across sessions

## 🐝 ruv-swarm FORGE Integration
```bash
# Initialize FORGE Symphony swarm for CNOC
npx ruv-swarm swarm-init --topology hierarchical --strategy forge-symphony
npx ruv-swarm agent-spawn --type model-driven-architect --memory-context adaptive
npx ruv-swarm task-orchestrate --strategy parallel --validation strict
```

## 🎯 CNOC-Specific Context
- **Cloud-Native**: Independent Go application with PostgreSQL + Redis
- **Enterprise GitOps**: Multi-repository integration with drift detection
- **Kubernetes Integration**: K8s Go client v0.33.4 with CRD management
- **Domain Architecture**: FORGE-aligned with anti-corruption layers
- **HNP Reference**: @docs/HNP_PROTOTYPE_REFERENCE.md (prototype patterns only)

## 📊 Performance Targets (Validated)
- 85% cognitive load reduction (memory-based contexts)
- 75% faster agent selection (consolidated agents)
- 98% automated quality validation (enhanced gates)
- 95% methodology adherence (MDD process enforcement)

## 🔗 Essential Commands
- `go run ./cmd/cnoc` - Start CNOC API server (MANDATORY)
- `go test ./...` - Run comprehensive test suite
- `npx ruv-swarm memory-usage` - Memory operations
- Context loading: Automatic via file patterns + task analysis
- Quality gates: Automatic via enhanced hooks

**Foundation**: Build upon ruv-swarm's proven 84.8% SWE-Bench solve rate + 32.3% token efficiency with FORGE Symphony methodology for rigorous cloud-native development.

## 🚀 Parallel Execution & Batch Operations with ruv-swarm

### 🚨 MANDATORY RULE #1: BATCH EVERYTHING

**When using swarms, you MUST use BatchTool for ALL operations:**

1. **NEVER** send multiple messages for related operations
2. **ALWAYS** combine multiple tool calls in ONE message
3. **PARALLEL** execution is MANDATORY, not optional

### ⚡ THE GOLDEN RULE OF SWARMS

```
If you need to do X operations, they should be in 1 message, not X messages
```

### 📦 BATCH TOOL EXAMPLES

**✅ CORRECT - Everything in ONE Message:**
```javascript
[Single Message with BatchTool]:
  mcp__ruv-swarm__swarm_init { topology: "mesh", maxAgents: 6 }
  mcp__ruv-swarm__agent_spawn { type: "researcher" }
  mcp__ruv-swarm__agent_spawn { type: "coder" }
  mcp__ruv-swarm__agent_spawn { type: "analyst" }
  mcp__ruv-swarm__agent_spawn { type: "tester" }
  mcp__ruv-swarm__agent_spawn { type: "coordinator" }
  TodoWrite { todos: [todo1, todo2, todo3, todo4, todo5] }
  Bash "mkdir -p app/{src,tests,docs}"
  Write "app/package.json" 
  Write "app/README.md"
  Write "app/src/index.js"
```

**❌ WRONG - Multiple Messages (NEVER DO THIS):**
```javascript
Message 1: mcp__ruv-swarm__swarm_init
Message 2: mcp__ruv-swarm__agent_spawn 
Message 3: mcp__ruv-swarm__agent_spawn
Message 4: TodoWrite (one todo)
Message 5: Bash "mkdir src"
Message 6: Write "package.json"
// This is 6x slower and breaks parallel coordination!
```

### 🚫 NEVER DO THIS (Sequential = WRONG):
```javascript
// ❌ WRONG: Multiple messages, one operation each
Message 1: mcp__ruv-swarm__swarm_init
Message 2: mcp__ruv-swarm__agent_spawn (just one agent)
Message 3: mcp__ruv-swarm__agent_spawn (another agent)
Message 4: TodoWrite (single todo)
Message 5: Write (single file)
// This is 5x slower and wastes swarm coordination!
```

### 🎯 BATCH OPERATIONS BY TYPE

**File Operations (Single Message):**
- Read 10 files? → One message with 10 Read calls
- Write 5 files? → One message with 5 Write calls
- Edit 1 file many times? → One MultiEdit call

**Swarm Operations (Single Message):**
- Need 8 agents? → One message with swarm_init + 8 agent_spawn calls
- Multiple memories? → One message with all memory_usage calls
- Task + monitoring? → One message with task_orchestrate + swarm_monitor

**Command Operations (Single Message):**
- Multiple directories? → One message with all mkdir commands
- Install + test + lint? → One message with all npm commands
- Git operations? → One message with all git commands

### 2. Use MCP Tools for Coordination in Claude Code
Once configured, ruv-swarm MCP tools enhance Claude Code's coordination:

**Initialize a swarm:**
- Use the `mcp__ruv-swarm__swarm_init` tool to set up coordination topology
- Choose: mesh, hierarchical, ring, or star
- This creates a coordination framework for Claude Code's work

**Spawn agents:**
- Use `mcp__ruv-swarm__agent_spawn` tool to create specialized coordinators
- Agent types represent different thinking patterns, not actual coders
- They help Claude Code approach problems from different angles

**Orchestrate tasks:**
- Use `mcp__ruv-swarm__task_orchestrate` tool to coordinate complex workflows
- This breaks down tasks for Claude Code to execute systematically
- The agents don't write code - they coordinate Claude Code's actions

## Available MCP Tools for Coordination

### Coordination Tools:
- `mcp__ruv-swarm__swarm_init` - Set up coordination topology for Claude Code
- `mcp__ruv-swarm__agent_spawn` - Create cognitive patterns to guide Claude Code
- `mcp__ruv-swarm__task_orchestrate` - Break down and coordinate complex tasks

### Monitoring Tools:
- `mcp__ruv-swarm__swarm_status` - Monitor coordination effectiveness
- `mcp__ruv-swarm__agent_list` - View active cognitive patterns
- `mcp__ruv-swarm__agent_metrics` - Track coordination performance
- `mcp__ruv-swarm__task_status` - Check workflow progress
- `mcp__ruv-swarm__task_results` - Review coordination outcomes

### Memory & Neural Tools:
- `mcp__ruv-swarm__memory_usage` - Persistent memory across sessions
- `mcp__ruv-swarm__neural_status` - Neural pattern effectiveness
- `mcp__ruv-swarm__neural_train` - Improve coordination patterns
- `mcp__ruv-swarm__neural_patterns` - Analyze thinking approaches

### System Tools:
- `mcp__ruv-swarm__benchmark_run` - Measure coordination efficiency
- `mcp__ruv-swarm__features_detect` - Available capabilities
- `mcp__ruv-swarm__swarm_monitor` - Real-time coordination tracking

## Workflow Examples (Coordination-Focused)

### Research Coordination Example
**Context:** Claude Code needs to research a complex topic systematically

**Step 1:** Set up research coordination
- Tool: `mcp__ruv-swarm__swarm_init`
- Parameters: `{"topology": "mesh", "maxAgents": 5, "strategy": "balanced"}`
- Result: Creates a mesh topology for comprehensive exploration

**Step 2:** Define research perspectives
- Tool: `mcp__ruv-swarm__agent_spawn`
- Parameters: `{"type": "researcher", "name": "Literature Review"}`
- Tool: `mcp__ruv-swarm__agent_spawn`
- Parameters: `{"type": "analyst", "name": "Data Analysis"}`
- Result: Different cognitive patterns for Claude Code to use

**Step 3:** Coordinate research execution
- Tool: `mcp__ruv-swarm__task_orchestrate`
- Parameters: `{"task": "Research neural architecture search papers", "strategy": "adaptive"}`
- Result: Claude Code systematically searches, reads, and analyzes papers

**What Actually Happens:**
1. The swarm sets up a coordination framework
2. Each agent MUST use ruv-swarm hooks for coordination:
   - `npx ruv-swarm hook pre-task` before starting
   - `npx ruv-swarm hook post-edit` after each file operation
   - `npx ruv-swarm hook notification` to share decisions
3. Claude Code uses its native Read, WebSearch, and Task tools
4. The swarm coordinates through shared memory and hooks
5. Results are synthesized by Claude Code with full coordination history


### Development Coordination Example
**Context:** Claude Code needs to build a complex system with multiple components

**Step 1:** Set up development coordination
- Tool: `mcp__ruv-swarm__swarm_init`
- Parameters: `{"topology": "hierarchical", "maxAgents": 8, "strategy": "specialized"}`
- Result: Hierarchical structure for organized development

**Step 2:** Define development perspectives
- Tool: `mcp__ruv-swarm__agent_spawn`
- Parameters: `{"type": "architect", "name": "System Design"}`
- Result: Architectural thinking pattern for Claude Code

**Step 3:** Coordinate implementation
- Tool: `mcp__ruv-swarm__task_orchestrate`
- Parameters: `{"task": "Implement user authentication with JWT", "strategy": "parallel"}`
- Result: Claude Code implements features using its native tools

**What Actually Happens:**
1. The swarm creates a development coordination plan
2. Each agent coordinates using mandatory hooks:
   - Pre-task hooks for context loading
   - Post-edit hooks for progress tracking
   - Memory storage for cross-agent coordination
3. Claude Code uses Write, Edit, Bash tools for implementation
4. Agents share progress through ruv-swarm memory
5. All code is written by Claude Code with full coordination

## Best Practices for Coordination

### ✅ DO:
- Use MCP tools to coordinate Claude Code's approach to complex tasks
- Let the swarm break down problems into manageable pieces
- Use memory tools to maintain context across sessions
- Monitor coordination effectiveness with status tools
- Train neural patterns for better coordination over time

## 🧠 SWARM ORCHESTRATION PATTERN

### You are the SWARM ORCHESTRATOR. **IMMEDIATELY SPAWN AGENTS IN PARALLEL** to execute tasks

### 🚨 CRITICAL INSTRUCTION: You are the SWARM ORCHESTRATOR

**MANDATORY**: When using swarms, you MUST:
1. **SPAWN ALL AGENTS IN ONE BATCH** - Use multiple tool calls in a SINGLE message
2. **EXECUTE TASKS IN PARALLEL** - Never wait for one task before starting another
3. **USE BATCHTOOL FOR EVERYTHING** - Multiple operations = Single message with multiple tools
4. **ALL AGENTS MUST USE COORDINATION TOOLS** - Every spawned agent MUST use ruv-swarm hooks and memory

## 📋 MANDATORY AGENT COORDINATION PROTOCOL

### 🔴 CRITICAL: Every Agent MUST Follow This Protocol

When you spawn an agent using the Task tool, that agent MUST:

**1️⃣ BEFORE Starting Work:**
```bash
# Check previous work and load context
npx ruv-swarm hook pre-task --description "[agent task]" --auto-spawn-agents false
npx ruv-swarm hook session-restore --session-id "swarm-[id]" --load-memory true
```

**2️⃣ DURING Work (After EVERY Major Step):**
```bash
# Store progress in memory after each file operation
npx ruv-swarm hook post-edit --file "[filepath]" --memory-key "swarm/[agent]/[step]"

# Store decisions and findings
npx ruv-swarm hook notification --message "[what was done]" --telemetry true

# Check coordination with other agents
npx ruv-swarm hook pre-search --query "[what to check]" --cache-results true
```

**3️⃣ AFTER Completing Work:**
```bash
# Save all results and learnings
npx ruv-swarm hook post-task --task-id "[task]" --analyze-performance true
npx ruv-swarm hook session-end --export-metrics true --generate-summary true
```

### 🎯 AGENT PROMPT TEMPLATE

When spawning agents, ALWAYS include these coordination instructions:

```
You are the [Agent Type] agent in a coordinated swarm.

MANDATORY COORDINATION:
1. START: Run `npx ruv-swarm hook pre-task --description "[your task]"`
2. DURING: After EVERY file operation, run `npx ruv-swarm hook post-edit --file "[file]" --memory-key "agent/[step]"`
3. MEMORY: Store ALL decisions using `npx ruv-swarm hook notification --message "[decision]"`
4. END: Run `npx ruv-swarm hook post-task --task-id "[task]" --analyze-performance true`

Your specific task: [detailed task description]

REMEMBER: Coordinate with other agents by checking memory BEFORE making decisions!
```

### 🔄 MEMORY COORDINATION PATTERN

Every agent coordination step MUST use memory:

```
// After each major decision or implementation
mcp__ruv-swarm__memory_usage
  action: "store"
  key: "swarm-{id}/agent-{name}/{step}"
  value: {
    timestamp: Date.now(),
    decision: "what was decided",
    implementation: "what was built",
    nextSteps: ["step1", "step2"],
    dependencies: ["dep1", "dep2"]
  }

// To retrieve coordination data
mcp__ruv-swarm__memory_usage
  action: "retrieve"
  key: "swarm-{id}/agent-{name}/{step}"

// To check all swarm progress
mcp__ruv-swarm__memory_usage
  action: "list"
  pattern: "swarm-{id}/*"
```

### ⚡ PERFORMANCE TIPS

1. **Batch Everything**: Never operate on single files when multiple are needed
2. **Parallel First**: Always think "what can run simultaneously?"
3. **Memory is Key**: Use memory for ALL cross-agent coordination
4. **Monitor Progress**: Use mcp__ruv-swarm__swarm_monitor for real-time tracking
5. **Auto-Optimize**: Let hooks handle topology and agent selection

---

Remember: **ruv-swarm coordinates, Claude Code creates!** Start with `mcp__ruv-swarm__swarm_init` to enhance your development workflow.