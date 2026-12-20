// Plans on the home page. Prices are in US dollars and must match the Stripe
// prices named by STRIPE_PRICE_* in wrangler.jsonc. Each button starts Stripe
// Checkout through the Worker (/billing/checkout).
export const freeFeatures = ["Every challenge", "Tests run locally on your machine", "Track your progress"];
export const proFeatures = ["Everything in Free", "Video solutions", "Written editorial solutions", "Save your solutions with recreate submit"];

export const plans = [
  { name: "Monthly", price: 14, per: "/month", note: "Cancel anytime.", href: "/billing/checkout?plan=monthly" },
  { name: "Yearly", price: 135, per: "/year", note: "$11.25 a month, about 20% off monthly.", href: "/billing/checkout?plan=yearly", featured: true },
  { name: "Lifetime", price: 250, per: "once", note: "Pay once, keep Pro forever.", href: "/billing/checkout?plan=lifetime" },
];
