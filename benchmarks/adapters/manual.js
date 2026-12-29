const valid = (s, min, max) =>
  typeof s === "string" && s.length >= min && s.length <= max;
export const parse = (x) =>
  !!x &&
  typeof x === "object" &&
  !Array.isArray(x) &&
  valid(x.name, 2, 60) &&
  valid(x.city, 2, 80) &&
  valid(x.postcode, 4, 12);
