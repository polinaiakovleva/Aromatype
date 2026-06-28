# Customer Review Transcript — Sprint 1 Review + UAT (Week 4)

**Date:** 25 June 2026
**Platform:** Yandex Telemost (online)
**Participants:**
- **Mark** — NeuroLife, Project Owner (@pavorkmert)
- **Nikita** — Team Lead
- **Danil** — Frontend Developer (ran the demo)

> **Publication status:** Published with customer's permission (confirmed in previous meetings).
>
> **Sanitisation:** Lightly edited for clarity. Non-substantive exchanges removed. Real names replaced with role labels. [inaudible] used where speech was unclear.

---

[00:00]
**Nikita:** Today's call is focused on showing what we've built. We wanted to hold this review last week but couldn't make it work. After the demo, we need you to go through three user acceptance testing scenarios for Assignment 4. Then we'll get your feedback and discuss plans for Sprint 2.

**Mark:** Sounds good.

---

[01:00]
**Nikita:** I'll start the screen share now.

**Mark:** Will there be a demo?

**Nikita:** Yes.

**Mark:** Actually — why are we watching a demo if I'll be going through the product myself for the UAT? Can you just give me access and I'll try it on my end?

**Nikita:** Good point — yes, let's do that.

*[Team sends bot username and web shop URL to Mark in chat.]*

---

[02:30]
**Nikita:** So the first UAT scenario is: open the bot, go through the survey, and view the recommendations.

*[Mark opens the bot on his device.]*

**Nikita:** What you saw before the survey was the Mini App — it requires an HTTPS certificate, so we're currently using an ngrok redirect. If we had a proper domain it would be cleaner.

**Mark:** If you need a domain, ask Misha — he can sort it out.

**Nikita:** Good to know, thanks.

---

[04:00]
**Mark:** How does the recommendation system work right now?

**Nikita:** Currently the recommendations are weighted mainly on gender and the last two questions. Questions 2 through 4 don't have as much impact yet — we're still refining the matching logic.

**Mark:** What methodology did you use to design the questions?

**Nikita:** We researched scientific literature on which characteristics predict fragrance preferences, and also asked potential users what criteria they'd want to filter by.

**Mark:** Here's my concern — the key thing is determining a person's *aroma type*. That needs to be properly grounded. There's research on things like genetics, how quickly someone tans, body type — mesomorph, ectomorph, endomorph. There must be scientific studies on this. If you run all of that through an LLM, it can generate well-grounded questions — not just "what do you want" but questions that actually lead the person to understand what suits them. I'll send you a link to a bot that determines colour type — it uses exactly this kind of methodology. Same principle should apply here.

**Nikita:** Understood. We'll research that and rebuild the question logic.

---

[07:00]
*[Mark views the recommendation results screen.]*

**Mark:** Not bad. Can you add an image to the card?

**Nikita:** Yes, we can add fragrance bottle images.

**Mark:** Also — that grey "Go to Shop" button. It doesn't match the font or spacing. Either redesign it or remove it entirely.

**Nikita:** We'll remove it and rethink the placement.

**Mark:** And there are two "Retake survey" buttons — one at the bottom and one somewhere else. Remove the duplicate.

**Nikita:** Fixed.

**Mark:** That blue button — it doesn't fit the colour palette at all. It's Telegram blue. Can you remove it or change the colour?

**Nikita:** Yes, we'll remove it.

---

[10:00]
*[Mark taps "Go to Shop" and is redirected to the web shop in an external browser.]*

**Mark:** This should stay inside the Mini App — don't open an external browser. That's much more convenient.

**Nikita:** Agreed, we'll fix that.

---

[11:30]
*[Mark browses the web shop catalogue.]*

**Mark:** Search works?

**Nikita:** Yes.

**Mark:** Then why are there two search bars? Remove the top one — it's redundant.

**Nikita:** The top one links to the catalogue tab. We'll remove it.

**Mark:** Also — I came in through Telegram. Do I have to log in again to do anything important on the shop?

**Nikita:** Currently yes — you need to authenticate to add to cart or view recommendations.

**Mark:** Fix that. When a user opens the Mini App through Telegram, their account should be created automatically from their Telegram identity. Then the web shop should pick that up seamlessly — no second login. If you do this properly, the experience will be excellent.

**Nikita:** Understood — we'll implement seamless auth from TMA initData.

---

[14:00]
*[Mark adds an item to the cart and views favourites.]*

**Mark:** The cart icon placement is inconvenient — I almost missed it. And the favourites are taking up a more prominent slot. Let's swap them: favourites go in the profile section, cart goes in the main navigation. That's much more intuitive.

**Nikita:** Makes sense, we'll switch them.

*[Mark tries to place an order.]*

**Mark:** There's nothing connected after "Place order" yet?

**Nikita:** Correct — checkout isn't implemented yet.

**Mark:** Add a payment stub — just a confirmation screen. That's enough for now.

---

[17:00]
*[Mark exits his profile/logs out.]*

**Mark:** Wait — I logged out, but the cart still has items. How?

**Nikita:** That's a bug — the cart isn't properly linked to the authenticated session. We'll fix it.

**Mark:** Yes, the cart needs to be tied to the profile. If you implement the seamless TMA auth properly, this should resolve itself.

---

[18:30]
**Mark:** Overall — not bad, I like it. The things I mentioned are small fixes. Once those are done it will be solid.

**Nikita:** Apart from those fixes, any other feature requests?

**Mark:** The most important thing is the methodology. Get the aroma type determination right — make it science-based. I'll send you the colour type bot link as a reference. Other than that: add the payment stub, and make everything work inside the Mini App. That's it.

**Nikita:** Got it. We'll prioritise those for Sprint 2.

**Mark:** Misha will review the technical side separately. Overall, it's looking good.

**Nikita:** Thank you Mark, have a good day.

**Mark:** You too. Goodbye everyone.

---

*End of transcript.*