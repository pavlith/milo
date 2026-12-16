import test from "node:test";
import assert from "node:assert/strict";
import { validMathLatex, parseMathLatex } from "../../pkgs/editor/src/math-render.ts";

test("bounded LaTeX subset produces structural MathML tokens", () => {
    const frac = parseMathLatex("\\frac{x^2}{2}");
    assert.equal(frac?.[0]?.tag, "mfrac");
    assert.equal(frac[0].children[0].children[0].tag, "msup");
    assert.equal(parseMathLatex("\\sqrt{x_1+\\alpha}")?.[0]?.tag, "msqrt");
    assert.equal(parseMathLatex("x_1^2")?.[0]?.tag, "msubsup");
    assert.equal(parseMathLatex("x^2_1")?.[0]?.tag, "msubsup");
    assert.equal(parseMathLatex("\\sum_{i=1}^{n} x_i")?.[0]?.tag,"msubsup");
});

test("unsafe, recursive and unsupported commands never enter the rendered AST", () => {
    for (const latex of ["", " ", "\\href{https://example.com}{x}", "\\htmlClass{bad}{x}",
        "<img src=x>", "\\frac{x}{", "x^", "a}}", "{a", "{".repeat(20)+"x"+"}".repeat(20),
        "a".repeat(513), "x\n2", "\\unknown{x}"]) {
        assert.equal(parseMathLatex(latex), null, latex);
    }
    assert.equal(validMathLatex("x^2+y^2"), true);
    assert.equal(validMathLatex("\\frac{x}{y}"), true);
});
