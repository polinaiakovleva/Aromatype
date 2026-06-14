# Customer Meeting Transcript — Week 2

**Date:** 11 June 2026, 13:03
**Platform:** Yandex Telemost (online)
**Participants:**
- **Mark** — NeuroLife, Project Owner
- **Nikita** — Team Lead, AromaType team
- **Polina** — Backend developer, AromaType team

> **Publication status:** Published with customer's permission.
>
> **Sanitisation note:** Lightly edited for clarity. Non-substantive exchanges, connection interruptions, and transcription artifacts removed. Real names replaced with role labels where applicable.

---

[00:00]
**Nikita:** We want to discuss the functional requirements for the project, the database structure, and a few points related to Assignment 2.

[00:20]
**Nikita:** The first item — as part of Assignment 2 we are required to create a public repository and agree on the MIT licence with you. It is set up in an interesting way: the GitLab instance is hosted by the university, but the repository is still required to be public.

*[Brief connection drop — Mark reconnects.]*

[01:10]
**Nikita:** To repeat: Assignment 2 requires us to create a public repository under the MIT licence, meaning our code will be open. The GitLab instance hosting it belongs to the university.

**Mark:** Understood.

[01:25]
**Nikita:** We also need written consent for the MIT licence specifically. A message from you after the call confirming agreement would be sufficient.

**Mark:** I can confirm verbally right now that I agree. For written consent — message me whatever text you need and I will send it back.

**Nikita:** Perfect, we will do that.

**Mark:** Other teams did not seem to need this, but go ahead and ask in the general team chat to double-check the requirement.

**Nikita:** We will. So — we have your agreement in principle.

---

[02:10]
**Nikita:** To give some context on what Assignment 2 requires from us this week: write user stories, define the scope of the first MVP, create a prototype, and deploy an initial working build of the product. Today we want to walk through our functional vision, share what we plan to build in the near term, and get your feedback and approval.

**Mark:** Sure, go ahead.

---

[03:00]
**Nikita:** We have divided AromaType into two components. The first is the Telegram Mini App — the recommendation tool. The second is a web shop where users can browse the catalogue and purchase fragrances.

The core Mini App flow looks like this: the user opens the bot, the Mini App launches, they answer 5–7 questions about their lifestyle and mood — as described in the project brief — the AI builds a scent profile and returns 3–5 fragrance recommendations as cards, each with a short explanation of why that fragrance was chosen. Each card has a "Buy" button that links to the product page in the web shop.

The web shop itself covers: a catalogue, search with filters, Telegram-based authentication, favourites, and potentially order history. We plan to build the web shop as the second phase, after the Mini App.

**Mark:** Agreed. One thing to add — include a cart as well.

**Nikita:** Noted, we will add that.

---

[05:30]
**Nikita:** Regarding the first deliverable — Assignment 2 requires us to deploy a technical foundation called MVP v0. Our MVP v0 will be a mock Mini App: the bot is registered, the Mini App opens in Telegram, shows a welcome screen, and the user can navigate to a placeholder survey step. The backend returns hardcoded mock data. This week we may also add a basic version of one survey question in its intended form.

**Mark:** That is fine, but none of this is relevant to me — this is for your assignment.

**Nikita:** Correct, it is primarily for the course requirement.

**Mark:** For the assignment, do whatever you need to close it well. What I want from you in parallel is the design of the shop and the Mini App, along with the chosen tech stack. The assignment tracking and reporting is your concern — you do not need to walk me through it.

**Nikita:** Understood. Though the assignment does require us to confirm these things with you formally.

**Mark:** You have confirmed everything. I give my approval. Is that sufficient?

**Nikita:** Most likely, yes.

---

[08:00]
**Nikita:** One more question about the web shop — on scope. Is it a full e-commerce store with online payment? Cart, catalogue, checkout?

**Mark:** Yes. What you can do is stub the payment for now — build the payment screen and flow, but do not connect a live payment provider yet. The actual payment service integration can be added later. Just make sure the UI and flow are in place so it can be swapped in cleanly.

**Nikita:** Got it — stub the payment flow, real integration later.

---

[10:00]
**Nikita:** Now a couple of questions about the database. Polina handles our backend — she has drafted a schema and wants to confirm a few points with you.

**Polina:** I will share my screen briefly. *(Screen share starts.)*

The main table is `perfume`. It stores: ID, name, image, description, brand, price, and the attributes used for matching recommendations.

**Mark:** *(reviewing)* That looks fine. Everything seems reasonable to me.

**Polina:** Great, thank you.

---

[12:00]
**Nikita:** In that case we have everything we needed. We have confirmed the product vision, received your approval on the user stories and MVP scope, and the database structure looks good. We will now move forward with development. Once we have something to show — including the design — we will reach out to you.

**Mark:** Sounds good.

**Nikita:** Have a good day and productive work.

**Mark:** Thank you, same to you. Goodbye.

**Nikita:** Goodbye.

---

*End of transcript.*
