import { Check } from "lucide-react";
import type { ReactNode } from "react";
import { Link, NavLink, useOutletContext } from "react-router";
import type { ShellContext } from "../app";
import { useForms, useStats } from "../data";
import { advice, type Reading, tutorialProgress } from "../lib/advice";
import { daysFromNow } from "../lib/format";

function Tabs() {
  return (
    <nav className="tabs" aria-label="Guide">
      <NavLink to="/guide" end>
        Get more leads
      </NavLink>
      <NavLink to="/guide/tutorial">Tutorial</NavLink>
    </nav>
  );
}

/** What the user's own numbers say. The advice stands without it. */
function Now({ reading, children }: { reading?: Reading; children: ReactNode }) {
  return (
    <div className={reading?.act ? "now act" : "now"}>
      {reading && <p>{reading.text}</p>}
      {children}
    </div>
  );
}

const FIRST_REPLY = `Hi Rae, thanks for asking about an AI chatbot.
One question so I can give you a useful answer: what do customers ask you most often today?
I can call tomorrow at 10:00 or 15:00. Which suits you?`;

export default function GuidePage() {
  const stats = useStats().data;
  const forms = useForms().data;
  return (
    <div className="guide">
      <header className="page-head">
        <h1>Get more leads</h1>
        <Tabs />
      </header>
      <p className="lede">Seven habits that bring in more requests and lose fewer of them. Your own numbers are next to each one, so start where something is waiting.</p>

      <ol className="tips">
        <li>
          <div>
            <h2>Offer something specific</h2>
            <p>“Contact us” makes people work out whether you can help. A list of services does that for them. Name each one as the customer would say it, such as “Cybersecurity check”, and put the one you most want to sell first.</p>
            <p>End the list with “Something else”. What people write there tells you which service to add next.</p>
          </div>
          <Now reading={forms && advice.page(forms)}>
            <Link to="/forms/new?type=request">Make a request page</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Ask only for what you will use</h2>
            <p>Every question is a reason to leave, and every answer helps you judge the lead. Keep a question only if it changes your first reply. Ask the rest in the conversation.</p>
            <p>Change one thing at a time, wait for some visits, then compare. Fewer questions is a good first test, not a rule.</p>
          </div>
          <Now reading={forms && advice.conversion(forms)}>
            <Link to="/forms">Compare your pages</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Put the link where people already look</h2>
            <p>Your email signature, your social profiles, your invoices, the top of your website, and a QR code at events. When you answer a question in a community, answer it fully first and add the link after.</p>
            <p>Give each place its own campaign name when you copy the link. Each lead then shows where it came from. Link to one service directly when the post is about that service.</p>
          </div>
          <Now reading={stats && advice.sharing(stats)}>
            <Link to="/forms">Copy a link to share</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Answer while they still care</h2>
            <p>
              Someone who just asked is thinking about the problem now, and may be asking others too. Aim for the same hour. Research on online enquiries points the same way:{" "}
              <a href="https://hbr.org/2011/03/the-short-life-of-online-sales-leads" target="_blank" rel="noreferrer">
                The Short Life of Online Sales Leads
              </a>
              .
            </p>
            <p>A first reply needs three things: what they asked for, one question, and a time to talk.</p>
            <blockquote>{FIRST_REPLY}</blockquote>
            <p>Leadline does not send you an email about a new request, so open Today a few times a day.</p>
          </div>
          <Now reading={stats && advice.speed(stats)}>
            <Link to="/leads?status=new&sort=score">See new leads, best first</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Follow up until you get a yes or a no</h2>
            <p>Silence usually means busy. Plan the next date each time you log a call or an email: for example after 2 days, then 5, then 10. Bring something new each time, such as an example or an answer to a question they had.</p>
            <p>Then close it politely and mark it lost. A clean list shows you who is really left.</p>
          </div>
          <Now reading={stats && advice.followUp(stats)}>
            <Link to={`/leads?sort=due&due_by=${daysFromNow(0)}`}>See who is due</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Ask happy customers who else needs this</h2>
            <p>People trust someone they know. Ask right after you deliver something they like, and ask for one name, not “anyone”. Add the person with the source Referral, so you can see how referrals do.</p>
          </div>
          <Now reading={stats && advice.referrals(stats)}>
            <Link to="/leads?status=won">See your customers</Link>
          </Now>
        </li>
        <li>
          <div>
            <h2>Once a week, do more of what wins</h2>
            <p>The source with the most leads may not be the one with the most customers. Compare the Won column on Today, spend next week's time on the best source, and drop one that has brought nobody.</p>
          </div>
          <Now reading={stats && advice.review(stats)}>
            <Link to="/">Compare sources</Link>
          </Now>
        </li>
      </ol>

      <section className="rules">
        <h2>Stay welcome</h2>
        <p>
          Write to people who asked you to. Don't buy lists. A request for one service is not a sign-up for your newsletter. Say who you are, and stop when someone asks. The rules depend on where you and they are: see the official
          guides for the{" "}
          <a href="https://www.ftc.gov/business-guidance/resources/can-spam-act-compliance-guide-business" target="_blank" rel="noreferrer">
            US
          </a>{" "}
          and the{" "}
          <a
            href="https://ico.org.uk/for-organisations/direct-marketing-and-privacy-and-electronic-communications/guide-to-pecr/electronic-and-telephone-marketing/electronic-mail-marketing/"
            target="_blank"
            rel="noreferrer"
          >
            UK
          </a>
          , or ask a lawyer.
        </p>
      </section>
    </div>
  );
}

function Step({ title, done, doneText, helps, action, children }: { title: string; done?: boolean; doneText?: string; helps: string; action: ReactNode; children: ReactNode }) {
  return (
    <li className={done ? "done" : ""}>
      <h2>{title}</h2>
      {done && (
        <p className="tick">
          <Check size={16} /> {doneText ?? "You've done this"}
        </p>
      )}
      {children}
      <p className="helps">
        <b>How it helps:</b> {helps}
      </p>
      <div className="actions">{action}</div>
    </li>
  );
}

export function TutorialPage() {
  const { newLead } = useOutletContext<ShellContext>();
  const stats = useStats().data;
  const forms = useForms().data;
  const done = stats && forms ? tutorialProgress(stats, forms) : undefined;
  return (
    <div className="guide">
      <header className="page-head">
        <h1>From stranger to customer</h1>
        <Tabs />
      </header>
      <p className="lede">
        Follow one request through Leadline. Rae is made up; the steps are real, and the first two take about five minutes. A step is ticked when your own leads show that you've done it.
      </p>

      <ol className="steps">
        <Step
          title="Publish a page that asks what people need"
          done={done?.publish}
          helps="requests arrive complete and in one place, not spread over inboxes and chats."
          action={
            <Link className="button primary" to="/forms/new?type=request">
              Make a request page
            </Link>
          }
        >
          <p>Start from the ready-made page. Change the services to what you really offer, read the preview, and choose Publish form.</p>
        </Step>
        <Step
          title="Share the link, one campaign name per place"
          done={done?.share}
          helps="every lead remembers where it came from, so you learn which place is worth your time."
          action={
            <Link className="button" to="/forms">
              Open your pages
            </Link>
          }
        >
          <p>Open the page under Forms. Type a campaign such as “newsletter”, pick a service to preselect if you like, and copy the link. Use the embed code to show the page inside your own website.</p>
          <p>Then open the link yourself and send a test request with your own email.</p>
        </Step>
        <Step
          title="Rae asks for an AI chatbot"
          done={done?.receive}
          doneText="You've had a request"
          helps="you call the most promising person first. If Rae writes again with the same email, it joins the same lead and not a second one."
          action={
            <Link className="button" to="/leads?sort=score">
              See leads by score
            </Link>
          }
        >
          <p>The request becomes a lead with a score out of 100. Open it to see which rules gave the points: a work email, a job title, a phone number, a real message. The score is a guide to who goes first, not a verdict.</p>
        </Step>
        <Step
          title="Call, write down what happened, set the next date"
          done={done?.contact}
          helps="nobody is forgotten. On the day, Rae is at the top of Today, with everything you said before."
          action={
            <Link className="button" to="/">
              Open Today
            </Link>
          }
        >
          <p>On the lead, choose Call, type one line, and pick when to follow up before you log it. Leadline moves the lead from New to Contacted for you. It does not place calls or send email: it keeps track of yours.</p>
        </Step>
        <Step
          title="Move the deal forward"
          done={done?.move}
          helps="one look shows what is stuck and how much open work is worth."
          action={
            <Link className="button" to="/pipeline">
              Open the pipeline
            </Link>
          }
        >
          <p>Rae has a budget and a date, so drag the lead to Qualified, and to Proposal when you send a price. Fill in the estimated value on the lead.</p>
        </Step>
        <Step
          title="Win, then look at what worked"
          done={done?.win}
          doneText={done && `You've won work worth ${done.wonValue}`}
          helps="next month you repeat what brought customers, not what brought clicks."
          action={
            <>
              <Link className="button" to="/guide">
                Get more leads
              </Link>
              <button type="button" onClick={newLead}>
                Add a referral
              </button>
            </>
          }
        >
          <p>Mark the lead Won. Today now counts it under its source. Ask Rae who else needs a chatbot, and add that person as a referral.</p>
        </Step>
      </ol>

      <section className="rules">
        <h2>Already have a list?</h2>
        <p>
          <Link to="/import">Import a CSV</Link> and match its columns. People you already have are skipped, and the rest get a score like everyone else.
        </p>
      </section>
    </div>
  );
}
