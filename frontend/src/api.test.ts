import { describe, expect, it } from "vitest";
import { validateForm } from "./api";
import { initialForm } from "./types";

describe("validateForm", () => {
  it("accepts valid defaults", () => {
    expect(() => validateForm(initialForm)).not.toThrow();
  });

  it("rejects inverted price range", () => {
    expect(() =>
      validateForm({ ...initialForm, minPrice: "600000", maxPrice: "400000" }),
    ).toThrow(/minPrice cannot be greater/);
  });

  it("rejects fractional pageSize", () => {
    expect(() => validateForm({ ...initialForm, pageSize: "2.5" })).toThrow(/pageSize/);
  });

  it("rejects zero pageSize", () => {
    expect(() => validateForm({ ...initialForm, pageSize: "0" })).toThrow(/pageSize/);
  });

  it("rejects fractional minBedrooms", () => {
    expect(() => validateForm({ ...initialForm, minBedrooms: "1.5" })).toThrow(/minBedrooms/);
  });

  it("rejects non-positive targetBudget", () => {
    expect(() => validateForm({ ...initialForm, targetBudget: "0" })).toThrow(/targetBudget/);
  });
});
