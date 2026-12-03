export type FaqItem = { question: string; answer: string };

export const faqs: FaqItem[] = [
  {
    question: "Is Seenly free?",
    answer: "Yes. Seenly is free and needs no credit card.",
  },
  {
    question: "Do I have to leave Gmail?",
    answer:
      "No. Seenly works inside your normal compose window. You write, format and send exactly as you do now.",
  },
  {
    question: "Will recipients know I am tracking?",
    answer:
      "Recipients are not notified. Seenly adds no badge, signature or visible text to your email. It adds one invisible image so an open can be recorded, and some mail clients let readers block images.",
  },
  {
    question: "What does Seenly store?",
    answer:
      "For each tracked email, Seenly stores the recipient address, the subject, the time of each open and the mail client signature. Tracking tokens and IP addresses are saved only as keyed hashes. Message bodies are never stored, and data is deleted after 90 days.",
  },
  {
    question: "How accurate is open tracking?",
    answer:
      "No tracker is exact. Security scanners, link checkers and some privacy features load images before a person reads a message. Seenly rates each open as human, automatic or unknown using the mail client signature and how soon after sending the open happened. Apple Mail Privacy Protection looks like an ordinary browser, so Seenly cannot reliably detect it.",
  },
  {
    question: "Can I turn tracking off for one email?",
    answer: "Yes. Use the switch beside Send before you send. Emails sent with the switch off are not tracked.",
  },
  {
    question: "Which browsers and devices work?",
    answer: "Seenly is a Chrome extension for Gmail on desktop. Gmail on mobile is not supported.",
  },
  {
    question: "How do I stop tracking and remove my data?",
    answer:
      "Remove the extension to stop tracking new emails. Tracked data is deleted automatically after 90 days.",
  },
];
