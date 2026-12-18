// Plans on the home page. Prices are in US dollars.
// Set each `href` to its checkout link once payments are set up.
export const freeFeatures = ["Every challenge", "Tests run locally on your machine", "Track your progress"];
export const proFeatures = ["Everything in Free", "Video solutions", "Written editorial solutions", "Submit your code for review", "AI tutor"];

export const plans = [
  { name: "Monthly", price: 14, per: "/month", note: "Cancel anytime.", href: "#pricing" },
  { name: "Yearly", price: 135, per: "/year", note: "$11.25 a month, about 20% off monthly.", href: "#pricing", featured: true },
  { name: "Lifetime", price: 250, per: "once", note: "Pay once, keep Pro forever.", href: "#pricing" },
];
