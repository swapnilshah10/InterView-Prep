# STAR Behavioral Answers — Swapnil Shah
**Tailored to fintech engineering culture at Razorpay, CRED, Groww, Zepto**

---

## The STAR Formula
- **S**ituation: Set the scene briefly
- **T**ask: What was YOUR responsibility
- **A**ction: Specific steps YOU took (not "we")
- **R**esult: Quantified outcome

Rule: Keep to 2-3 minutes per answer. Don't over-explain the situation.

---

## Q1: Tell me about your biggest technical impact.

**S:** At JM Financial's BlinkX trading platform (500K DAU), our app-init API — the first endpoint hit when users open the app — was degrading from 800ms to over 2 seconds under load during market-open hours (9:00-9:30 AM IST). Users were being locked out of the app at the worst possible time.

**T:** I owned the investigation and fix end-to-end. No one assigned this to me — I noticed it from our Grafana dashboards and flagged it as critical.

**A:** I profiled the endpoint using Prometheus histograms and Loki log correlation. Found two root causes: (1) an N+1 query pattern — the endpoint was making individual DB calls per holding record instead of batch fetching, and (2) HikariCP connection pool sized for average load, not peak. I rewrote the query with a JOIN + batch strategy and tuned the pool max connections based on our measured concurrency requirements.

**R:** Response time went from 800ms (degrading to 2s+) to a consistent 20-30ms — a 97% reduction. No customer lockouts during market open for the following quarter. This became a reference case internally for performance-first development.

---

## Q2: Production incident under pressure.

**S:** During high-volatility market hours, our Kafka-based order confirmation consumer started silently dropping messages. Customers were executing trades but not seeing confirmation notifications — in a trading platform, this creates panic.

**T:** I was on rotation and the alert fired at 9:20 AM — worst possible time. I had to diagnose and resolve in real-time with customers actively trading.

**A:** I opened Grafana immediately — checked consumer group lag (spiking rapidly), then correlated with Loki logs. Found the consumer was hitting max.poll.interval.ms timeout: our batch processing was taking longer than Kafka's allowed poll interval, triggering a consumer group rebalance, which was then interrupting mid-batch commits. I pushed a hotfix (increased max.poll.interval.ms, reduced max.poll.records to smaller batches) to our staging environment for a 2-minute smoke test, then deployed to production.

**R:** Consumer lag normalized within 2 minutes of deployment. Total customer-visible impact: approximately 8 minutes. I then wrote a post-mortem and added a Prometheus alert for consumer lag > 1000 messages — we caught the next similar issue in staging before it hit production.

---

## Q3: System you designed from scratch.

**S:** JM Financial needed to expose their trading APIs to external developers — algo traders, third-party apps. There was no existing developer portal or external API program.

**T:** I was assigned as sole technical lead for this project: design, implement, and ship the Trading API Developer Portal.

**A:** I designed an OAuth-style auth flow suitable for a trading context: developers generate an api_key → on each session, request_token is fetched → client computes SHA-256(api_key + request_token + api_secret) → exchanges for access_token (15-min expiry). I designed the DB schema for API keys (hashed storage, never plaintext), rate limiting per key, usage analytics. Implemented in Spring Boot with Spring Security and Redis for token storage and rate limiting. Built the developer documentation portal alongside.

**R:** Shipped in 6 weeks solo. The portal enabled our first set of external API integrations. The SHA-256 based auth flow followed the same pattern as Zerodha Kite Connect — which I had studied as a reference.

---

## Q4: Disagreement with a technical decision.

**S:** Early in my role, the team was planning to use a fixed-window rate limiter for our trading APIs. I disagreed — fixed window has a well-known burst vulnerability at window boundaries.

**T:** I needed to make the case for sliding window without overstepping — I was the newest engineer on the team.

**A:** I prepared a short write-up with a concrete example: if limit is 10 requests/minute, a user can send 10 at 11:59 and 10 at 12:00 — 20 requests in 2 seconds. I found real cases of this pattern being abused at other fintech companies. I proposed sliding window with the Redis+Lua implementation I had prototyped. Presented it to the team in our next design review.

**R:** Team agreed to go with sliding window. I then built and deployed it. This became the production rate limiter. I learned that data + concrete examples are more persuasive than strong opinions alone.

---

## Q5: Why are you leaving JM Financial?

This is not a STAR question but matters.

"JM Financial has been exceptional for building a strong foundation — I've owned production systems at scale, made real design decisions under pressure, and shipped everything from distributed rate limiters to Kafka event pipelines. I'm proud of the work.

What I'm looking for now is the next level of scale and engineering challenge. I want to work with Go as a primary language, on distributed systems with more complex consistency challenges than what a 500K DAU platform demands, and on a team where I can grow toward a Staff Engineer trajectory faster. [Company]'s backend engineering challenges are exactly that — and I've been following [specific blog post / engineering talk] which made me want to be part of what you're building."

---

## Q6: Handling a tight deadline.

**S:** Our BOD (Beginning of Day) batch job — which processes 3-6 million customer holdings and positions records each morning — had grown too slow as the user base scaled. It was running at 40 minutes, and regulatory requirements meant it HAD to complete before market open at 9:15 AM IST.

**T:** I was assigned to bring the runtime under 15 minutes with no infrastructure cost increase.

**A:** Profiled the job: single-threaded sequential processing of records. Re-engineered to use a ThreadPoolExecutor with N threads (equal to 2x CPU cores), chunked the records into N equal batches, processed in parallel. Added JDBC batch writes to reduce round trips. Optimized the holding query to batch fetch by chunk instead of per-record.

**R:** Runtime went from 40 minutes to 8 minutes — an 80% reduction. We now have a 67-minute buffer before market open, which means we can safely add more customers without BOD becoming a risk.

---

## Questions to Ask at End of Interview

Choose 2-3 based on round:

**For technical rounds:**
1. "What's the hardest distributed systems problem your team has faced this year?"
2. "How do you make technology decisions — is there a formal design review process?"
3. "What does your observability stack look like? Do you have distributed tracing?"

**For hiring manager round:**
1. "What would success look like for this role at the 6-month mark?"
2. "What's the career progression path from this role? What have recent people in this role grown into?"
3. "Is there opportunity to contribute to Go-heavy services from day one?"

**For bar raiser / senior rounds:**
1. "What's the biggest technical bet the company is making right now?"
2. "How do you balance technical debt vs feature velocity?"
