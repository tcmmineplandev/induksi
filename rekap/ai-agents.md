# AI Agents

> Sumber: roadmap.sh
> Roadmap terkait: AI Engineer Roadmap, AI and Data Scientist Roadmap, MLOps Roadmap, AI Red Teaming Roadmap, Prompt Engineering Roadmap

## Learn the Prerequisites

- Basic Backend Development
- Git and Terminal Usage
- REST API Knowledge
- Backend Beginner Roadmap
- Git and GitHub Roadmap
- API Design Roadmap

## LLM Fundamentals

### Transformer Models and LLMs
- Model Mechanism
- Tokenization
- Context Windows
- Token Based Pricing

### Generation Controls
- Temperature
- Frequency Penalty
- Presence Penalty
- Top-p
- Stopping Criteria
- Max Length

### Model Landscape
- Open Weight Models
- Closed Weight Models
- Model Families and Licences
- Streamed vs Unstreamed Responses
- Reasoning vs Standard Models
- Fine-tuning vs Prompt Engineering

### Lainnya
- Embeddings and Vector Search
- Understand the Basics of RAG
- Pricing of Common Models

## Prompt Engineering

**Apa itu Prompt Engineering:**
- Be specific in what you want
- Provide additional context
- Use relevant technical terms
- Use Examples in your Prompt
- Iterate and Test your Prompts
- Specify Length, format, etc

**Writing Good Prompts** → Prompt Engineering Roadmap

## AI Agents 101

- What are AI Agents?
- What are Tools?

### Agent Loop
1. Perception / User Input
2. Reason and Plan
3. Acting / Tool Invocation
4. Observation & Reflection

**Example Usecases:**
- Personal assistant
- Code generation
- Data analysis
- Web Scraping / Crawling
- NPC / Game AI

## Tools / Actions

### Tool Definition
- Name and Description
- Input / Output Schema
- Error Handling
- Usage Examples

### Examples of Tools
- Web Search
- Code Execution / REPL
- Database Queries
- API Requests
- Email / Slack / SMS
- File System Access

## Agent Memory

- What is Agent Memory?
- Short Term Memory (Within Prompt)
- Long Term Memory (Vector DB / SQL / Custom)
- Episodic vs Semantic Memory
- RAG and Vector Databases
- User Profile Storage
- Summarization / Compression
- Forgetting / Aging Strategies

## Agent Architectures

- ReAct (Reason + Act)
- Chain of Thought (CoT)
- RAG Agent

### Model Context Protocol (MCP)
- MCP Hosts
- MCP Client
- MCP Servers
- Creating MCP Servers
- Core Components
- Deployment Modes
  - Local Desktop
  - Remote / Cloud

### Other Architecture Patterns
- Planner Executor
- DAG Agents
- Tree-of-Thought

## Building Agents

### Manual (from scratch)
- Direct LLM API calls
- Implementing the agent loop
- Parsing model output
- Error & Rate-limit handling

### LLM Native "Function Calling"
- OpenAI Functions Calling
- Gemini Function Calling
- OpenAI Assistant API

### Building Using Frameworks
- Langchain
- LlamaIndex
- Haystack
- AutoGen
- CrewAI
- Smol Depot
- Anthropic Tool Use

## Evaluation and Testing

- Metrics to Track
- Unit Testing for Individual Tools
- Integration Testing for Flows
- Human in the Loop Evaluation

**Frameworks:**
- LangSmith
- Ragas
- DeepEval

## Debugging and Monitoring

- Structured logging & tracing

**Observability Tools:**
- LangSmith
- Helicone
- LangFuse
- openllmetry

## Security & Ethics

- Prompt Injection / Jailbreaks
- Tool sandboxing / Permissioning
- Data Privacy + PII Redaction
- Bias & Toxicity Guardrails
- Safety + Red Team Testing
