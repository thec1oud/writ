# RFC 8785 test vectors

Each `<name>.input.json` is canonicalized and compared byte for byte with
`<name>.expected.json`. All of them come from the text of RFC 8785:

- `serialization`: the sample object of section 3.2.2, and the bytes section
  3.2.4 gives for it, decoded from their hexadecimal form.
- `sorting`: the sample object of section 3.2.3, and the same object with its
  properties in the order that section expects.
- `numbers`: the values of Appendix B, Table 1, except NaN and Infinity, which
  JSON cannot hold. The table gives each value as IEEE 754 bits; the input
  writes it in exponent form with 17 significant digits, which names exactly
  that double, and the expected output is the table's JSON representation.
