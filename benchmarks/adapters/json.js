import { Type } from "@sinclair/typebox";
const field = (minLength, maxLength) => Type.String({ minLength, maxLength });
export default Type.Object({
  name: field(2, 60),
  city: field(2, 80),
  postcode: field(4, 12),
});
