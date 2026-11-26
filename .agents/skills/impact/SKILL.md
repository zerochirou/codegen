---
name: impact
description: Quantitative blast-radius and architectural impact analysis calculating risk scores, dependency metrics, and test coverage before writing code.
---

# /impact — Quantitative Blast Radius & Impact Analysis

Use this skill immediately after `/architect` (and before `/build`) to audit the planned changes against the live codebase. Evaluate architectural ripple effects and output concrete **numerical metrics** and a **Risk Assessment Score** before any code is modified.

---

## 1. Analysis Workflow

1. **Symbol & Caller Fan-Out**: Trace all symbols, interfaces, structs, functions, and files planned for addition, modification, or removal. Count direct call-sites and imported packages.
2. **Blast Radius Radius Computation**: Calculate the total number of dependent files, packages, and tests impacted.
3. **Breaking Change Probability**: Quantify API contract shifts, schema alterations, serialization formats, or CLI flag updates.
4. **Test Suite Exposure**: Count affected unit/integration tests vs total project tests to determine the test regression surface.
5. **Mitigation Delta**: If the calculated Composite Risk Score exceeds `60/100`, specify concrete containment steps (shims, backward compatibility layers, fallback migrations) before proceeding to `/build`.

---

## 2. Quantitative Metric Formulas

Calculate each dimension on a standard 0–100 scale:

* **Direct Blast Radius (DBR)**:
  $$\text{DBR} = \min\left(100, (\text{Affected Files} \times 10) + (\text{Modified Callers} \times 3)\right)$$
* **Coupling Depth Index (CDI)**:
  $$\text{CDI} = \min\left(100, (\text{Max Import Depth} \times 15) + (\text{Cross-Package Dependents} \times 8)\right)$$
* **Contract Volatility Score (CVS)**:
  * `0` = Purely additive / internal non-exported functions
  * `30` = Internal signature change with all callers refactored within package
  * `60` = Exported public API or CLI command flag modification
  * `90` = Breaking database schema / MCP protocol / serialization format shift
* **Test Vulnerability Ratio (TVR)**:
  $$\text{TVR} = \frac{\text{Impacted Tests}}{\max(1, \text{Total Existing Tests})} \times 100$$
* **Composite Risk Score (CRS)**:
  $$\text{CRS} = (0.35 \times \text{DBR}) + (0.25 \times \text{CDI}) + (0.25 \times \text{CVS}) + (0.15 \times \text{TVR})$$

---

## 3. Mandatory Metric Output Schema

Always format the final `/impact` analysis with the following structured metrics table and scorecard:

```markdown
### 📊 Impact Analysis Metrics

| Metric Dimension | Raw Count | Normalized Score (0-100) | Risk Band |
| :--- | :---: | :---: | :---: |
| **Files Impacted (Direct / Transitive)** | `<N_direct> / <N_transitive>` | `<Score>` | `Low / Med / High` |
| **Call Sites Affected** | `<N_callers>` | `<Score>` | `Low / Med / High` |
| **Exported API / Interface Shifts** | `<N_symbols>` | `<Score>` | `None / Minor / Major` |
| **Test Surface Affected** | `<N_tests> of <Total_tests>` | `<TVR>%` | `Low / Med / High` |
| **Schema / Protocol Changes** | `<None / Additive / Breaking>` | `<CVS>` | `Safe / Caution / Critical` |

---

### 🧮 Scorecard & Risk Verdict

* **Direct Blast Radius (DBR):** `<Score>/100`
* **Coupling Depth Index (CDI):** `<Score>/100`
* **Contract Volatility Score (CVS):** `<Score>/100`
* **Test Vulnerability Ratio (TVR):** `<Score>/100`
* **Composite Risk Score (CRS):** **`<Final_CRS>/100`** — `[SAFE: 0-35 | MODERATE: 36-60 | HIGH RISK: 61-80 | CRITICAL: 81-100]`

---

### 🛡️ Mitigation & Execution Gate
* **Gate Verdict:** `PASS` (CRS ≤ 60) | `REQUIRES SHIM` (CRS > 60) | `BLOCK/RE-ARCHITECT` (CRS > 80)
* **Required Fallback / Shims:** `<Specific steps or 'None needed'>`
* **Targeted Verification Tests:** `<List of exact test packages or flags to run>`
```
