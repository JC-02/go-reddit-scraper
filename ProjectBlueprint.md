### **Technical Design Document: Go Reddit Scraper**

**Document Version:** 2.0
**Date:** November 11, 2025
**Status:** Finalized for Development

### **1.0 Project Charter**

**1.1 Project Title:** Go Reddit Scraper

**1.2 Core Function:** A private, automated pipeline that scrapes targeted Reddit content, uses a local AI to generate unique narrative ideas, and presents them in a clean, personal web interface.

**1.3 Mission Statement:** To build a robust, sophisticated, and fully automated content inspiration tool as a standout portfolio project. The primary goal is to demonstrate deep technical expertise in modern backend development, AI integration, and full-stack application architecture.

**1.4 Guiding Principles:**
*   **Technical Excellence:** Every architectural choice must be deliberate, modern, and justifiable, prioritizing industry-standard, well-regarded technologies.
*   **Automation is Key:** The entire pipeline, from data ingestion to idea generation, must run autonomously without daily manual intervention.
*   **Efficiency & Lightweight Operation:** The system will be optimized for performance and minimal resource consumption, leveraging free tiers and open-source software to eliminate cost.
*   **Developer-Centric Design:** As the sole user, the project's design will prioritize ease of maintenance, deployment, and modification.

### **2.0 System Goals & Scope**

**2.1 Primary Objective:** To create a personal, daily source of 10 semantically unique story ideas derived from specified subreddits.

**2.2 Functional Requirements:**
*   The system must scrape posts and comments from user-defined subreddits.
*   The system must process the scraped text through a locally-hosted LLM.
*   The system must guarantee the semantic uniqueness of its daily output using vector embeddings.
*   The system must store and present the generated ideas via a private web interface.
*   The entire process must be triggered automatically on a daily schedule.

**2.3 Non-Functional Requirements:**
*   **Maintainability:** The codebase will be clean, well-documented, and modular.
*   **Security:** API endpoints for the background worker must be protected.
*   **Cost:** The entire project must operate within the free tiers of all chosen services.

### **3.0 Comprehensive Technical Architecture (Vercel-Optimized)**

This architecture is designed around your preference for Vercel, using a hybrid model to handle the different workloads effectively.

**3.1 System Overview Diagram:**
`(Vercel Cron Job) --triggers--> [Go Worker Service (on Fly.io)] --scrapes--> (Reddit API) --processes--> (Ollama) --stores--> [Postgres DB (on Supabase)]`

`[Next.js Frontend (on Vercel)] --requests--> [Go API (Vercel Serverless Function)] --reads--> [Postgres DB (on Supabase)]`

**Critique & Explanation of the Hybrid Model:**
You've chosen Vercel for hosting. Vercel is unparalleled for hosting frontends and serverless functions but is not designed for long-running, intensive background tasks. Its serverless functions have a maximum execution time (e.g., 10-60 seconds on the free tier) which our full scrape-and-generate pipeline will likely exceed.

Therefore, we will use a sophisticated, industry-standard **hybrid architecture**:
1.  **Vercel** will handle what it does best: hosting our fast frontend and a lightweight, serverless Go API for data retrieval.
2.  A **separate container host** (with a generous free tier) will run our long-running Go background worker.
3.  **Vercel Cron Jobs** will act as the "scheduler," triggering our background worker via a secure webhook.

This demonstrates a mature understanding of platform limitations and how to architect around them.

---

**3.2 Frontend Layer**
*   **Primary Recommendation: Next.js (React)**
    *   **Reasoning:** As Vercel's flagship framework, Next.js offers the most seamless deployment experience and integration with the platform's features (like Server-Side Rendering, Image Optimization, and Serverless Functions). It is the most widely adopted and praised framework in the industry, making it a powerful resume item. Its component-based architecture is perfect for our simple UI.
    *   **Strengths:** Vercel synergy, massive ecosystem, industry standard.
    *   **Weaknesses:** Can be more complex than SvelteKit for simple projects, but the Vercel benefits outweigh this.
*   **Secondary Recommendation: SvelteKit**
    *   **Reasoning:** Remains an excellent choice for performance and developer experience. Vercel has first-class support for it. It's a fantastic technology, but Next.js has a slight edge in terms of being the "default" industry-standard choice for a Vercel-hosted project.
*   **Final Decision:** **Next.js**. It aligns best with the chosen hosting platform and the goal of using widely adopted, industry-standard technology.
*   **Styling:** **Tailwind CSS**. Its utility-first approach is fast, maintainable, and integrates perfectly with Next.js.

---

**3.3 Backend & API Layer (Decoupled)**
This is now split into two distinct components: the API for the frontend, and the background worker for processing.

**Component 1: The API (Data Retrieval)**
*   **Technology:** **Golang Serverless Function on Vercel**.
    *   **Reasoning:** Vercel supports Go for its serverless functions. We will write a lightweight Go API (using the standard `net/http` library for simplicity) with endpoints like `/api/ideas` that simply read from our PostgreSQL database. This API's only job is to serve data to the Next.js frontend. It's fast, efficient, and fits perfectly within Vercel's model.

**Component 2: The Background Worker (Data Ingestion & AI Core)**
*   **Technology:** **Containerized Golang Application**.
    *   **Reasoning:** This is the heart of the system. It contains the Reddit scraper, the Ollama client, and the uniqueness pipeline. It's a long-running, resource-intensive job that needs its own environment.
    *   **Hosting Recommendation: Fly.io**
        *   **Reasoning:** Fly.io's free tier includes enough resources to run a small Go application and an Ollama instance (potentially in the same container or as two separate "machines"). Their model is built around running Docker containers, which aligns perfectly with our architecture. It's lightweight, efficient, and developer-friendly.
        *   **Secondary Host: Railway.app.** A very similar and equally valid alternative to Fly.io.
*   **Automation Trigger:** **Vercel Cron Jobs**.
    *   **Reasoning:** This is the native Vercel solution for scheduling. We will configure a daily cron job that sends a secure `POST` request to a special endpoint on our Go worker (e.g., `/api/v1/trigger-job`). This endpoint will be protected by a shared secret (an auth token) to prevent unauthorized execution.

---

**3.4 AI Core & Data Processing**
*   **This section remains identical to the previous blueprint.** The choice of **Ollama** to self-host **Llama 3** and **nomic-embed-text** is technically impressive, free, and privacy-preserving. The **RAG & Uniqueness Pipeline** using cosine similarity remains the core, standout technical feature.

---

**3.5 Data Storage**
*   **Primary Recommendation: PostgreSQL (hosted on Supabase)**
    *   **Reasoning:** PostgreSQL is the most advanced and widely-praised open-source relational database. For a project demonstrating technical depth, it is superior to SQLite. **Supabase** offers a generous free tier for a full Postgres instance, which is incredibly easy to set up and provides a connection string you can plug directly into your Go applications (both the Vercel function and the Fly.io worker). This is the industry-standard approach.
    *   **Strengths:** Robust, feature-rich, scalable, industry standard.
*   **Secondary Recommendation: SQLite**
    *   **Reasoning:** Still a valid choice for extreme simplicity, especially during initial local development. However, managing a file-based database across two separate services (Vercel and Fly.io) can be complex. A centralized cloud database like Postgres is the cleaner architectural pattern.
*   **Final Decision:** **PostgreSQL via Supabase**. It's professional, robust, free, and architecturally sound for our decoupled system.

---

### **4.0 Phased Development Roadmap (Revised)**

**Phase 1: Local Foundation & Core Logic (Weeks 1-2)**
*   **Goal:** Build and validate the entire data-to-idea pipeline locally.
*   **Tasks:**
    *   1.1: Initialize Go project for the worker; set up Git.
    *   1.2: Build the concurrent Reddit scraper and the Ollama client.
    *   1.3: Set up a local PostgreSQL database using Docker.
    *   1.4: Implement the full RAG & Uniqueness Pipeline, saving results to the local Postgres DB.
*   **Milestone:** A single Go application, runnable from the command line, that successfully populates a local database with 10 unique ideas.

**Phase 2: Decoupling & API Development (Week 3)**
*   **Goal:** Split the local application into the two required backend components.
*   **Tasks:**
    *   2.1: Refactor the Go project into two sub-applications: the background worker and the serverless API.
    *   2.2: The worker will contain the scraper/AI logic. Add a secure `/trigger-job` endpoint.
    *   2.3: The API will contain only the database-reading logic for the frontend.
    *   2.4: Test both components locally, ensuring they can connect to the same Postgres Docker container.
*   **Milestone:** Two distinct Go applications that perform their separate roles correctly.

**Phase 3: Deployment & Automation (Weeks 4-5)**
*   **Goal:** Deploy all components to their respective cloud platforms and automate the workflow.
*   **Tasks:**
    *   3.1: Set up a free Postgres instance on Supabase and migrate connection strings.
    *   3.2: Write a `Dockerfile` for the Go worker and deploy it to Fly.io.
    *   3.3: Configure the Go serverless function and deploy it to Vercel.
    *   3.4: Configure a Vercel Cron Job to send a daily webhook to the worker's secure endpoint on Fly.io.
    *   3.5: Run end-to-end tests to confirm the entire automated cloud pipeline works.
*   **Milestone:** The backend is fully deployed and autonomously generating ideas into the cloud database each day.

**Phase 4: Frontend Development (Weeks 6-7)**
*   **Goal:** Build the user interface to display the results.
*   **Tasks:**
    *   4.1: Initialize a Next.js project.
    *   4.2: Build the UI components to fetch and display ideas from the Vercel Go API.
    *   4.3: Style the interface with Tailwind CSS.
    *   4.4: Deploy the Next.js application to Vercel.
    *   4.5: Set up a GitHub Actions CI/CD pipeline for automated testing and deployment of all components on pushes to `main`.
*   **Milestone:** A complete, fully-automated, and privately accessible full-stack application.

### **5.0 Project Maintenance & Evolution**

**5.1 Maintenance Plan:**
*   **Logging:** Both the Vercel functions and the Fly.io worker will output structured logs. These can be checked via their respective platform dashboards to diagnose any issues in the daily run.
*   **Dependency Management:** Use GitHub's Dependabot to automatically scan and create pull requests for outdated dependencies in both the Go and Next.js applications.

**5.2 Future Personal Enhancements:**
*   **Advanced Prompt Engineering:** Experiment with different LLM prompting techniques (e.g., Chain of Thought, Self-Correction) to improve idea quality.
*   **Model Fine-Tuning:** Explore fine-tuning a smaller LLM on a curated dataset of high-quality story ideas.
*   **Alternative Data Sources:** Add modules to the Go worker to scrape other sources like Hacker News or specific RSS feeds.