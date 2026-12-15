"use client";

import { useState } from "react";
import { earlier, mapCondition, mapStep, stepOf, takesValue, operators, type Model, type Test } from "../lib/builder";
import { lookupOp, type Catalogue, type FieldSpec } from "../lib/catalogue";
import { hasKey, type Key } from "../lib/i18n";
import { useT } from "../lib/lang";
import { issueMessage } from "../lib/messages";
import Field from "./field";

type Issue = { node?: string; field?: string; error?: string };

// Panel edits one node: a trigger or a reaction (its parameters and settings) or the condition (its tests). The data
// picker lists the keys the earlier nodes publish; with a field focused, a click inserts `{{ node.key }}` in it.
export default function Panel({
  model,
  catalogue,
  id,
  issues,
  onEdit,
  onChangeOp,
  onRemove,
  onClose,
}: {
  model: Model;
  catalogue: Catalogue | undefined;
  id: string;
  issues: Issue[];
  onEdit: (change: (m: Model) => Model) => void;
  onChangeOp: () => void;
  onRemove: () => void;
  onClose: () => void;
}) {
  const { t } = useT();
  const [active, setActive] = useState<string | null>(null);
  const message = (field: string) => {
    const hit = issues.find((i) => i.node === id && (i.field ?? "") === field);
    return hit ? issueMessage(t, hit.error) : undefined;
  };
  const keys = earlier(model, id).flatMap((s) => {
    const kind = s.id === model.trigger?.id ? "trigger" : "reaction";
    return (lookupOp(catalogue, s.service, s.op, kind)?.publishes ?? []).map((k) => ({ path: `${s.id}.${k.key}`, type: k.type }));
  });

  const setField = (name: string, value: unknown) => onEdit((m) => mapStep(m, id, (s) => ({ ...s, fields: { ...s.fields, [name]: value } })));
  const setTest = (i: number, patch: Partial<Test>) =>
    onEdit((m) => mapCondition(m, id, (c) => ({ ...c, tests: c.tests.map((test, j) => (j === i ? { ...test, ...patch } : test)) })));

  const step = stepOf(model, id);
  const condition = model.condition?.id === id ? model.condition : undefined;
  const isTrigger = model.trigger?.id === id;
  const op = step && lookupOp(catalogue, step.service, step.op, isTrigger ? "trigger" : "reaction");
  const title = condition ? t("builder.condition") : (catalogue?.services.find((s) => s.id === step?.service)?.name ?? t("builder.chooseService"));

  // insert puts a key in the focused field, at its end. The focused field is a parameter or a test's value.
  const insert = (path: string) => {
    if (!active) return;
    const token = `{{ ${path} }}`;
    const test = /^tests\[(\d+)\]\.(value|compare_to)$/.exec(active);
    if (test) {
      const i = Number(test[1]);
      const key = test[2] as "value" | "compare_to";
      const current = condition?.tests[i]?.[key] ?? "";
      setTest(i, key === "value" ? { value: current + token } : { compare_to: current + token });
      return;
    }
    const current = step?.fields[active];
    setField(active, `${typeof current === "string" ? current : ""}${token}`);
  };

  return (
    <aside className="side" aria-labelledby="panel-title">
      <div className="side-head">
        <h2 id="panel-title">{title}</h2>
        <button type="button" className="link-button" onClick={onClose}>
          {t("common.close")}
        </button>
      </div>

      {step && (
        <>
          <section aria-labelledby="panel-params">
            <h3 id="panel-params">{t("builder.parameters")}</h3>
            {!op && <p className="muted">{catalogue ? t("builder.chooseService") : t("common.loading")}</p>}
            {op && !op.loaded && <p role="status">{t("common.loading")}</p>}
            {op?.loaded && op.fields.length === 0 && <p className="muted">{t("builder.noParameters")}</p>}
            {op?.loaded &&
              op.fields.map((spec) => (
                <ParamField
                  key={spec.name}
                  id={`${id}-${spec.name}`}
                  spec={spec}
                  value={step.fields[spec.name]}
                  error={message(spec.name)}
                  onChange={(v) => setField(spec.name, v)}
                  onFocus={() => setActive(spec.name)}
                />
              ))}
          </section>

          {!isTrigger && (
            <section aria-labelledby="panel-settings">
              <h3 id="panel-settings">{t("builder.settings")}</h3>
              <label className="check">
                <input type="checkbox" checked={step.continueOnFailure} onChange={(e) => onEdit((m) => mapStep(m, id, (s) => ({ ...s, continueOnFailure: e.target.checked })))} />{" "}
                {t("builder.continueOnFailure")}
              </label>
            </section>
          )}
        </>
      )}

      {condition && (
        <section aria-labelledby="panel-tests">
          <fieldset className="radio-group">
            <legend id="panel-tests">{t("builder.tests")}</legend>
            <label className="check">
              <input type="radio" name={`${id}-match`} checked={condition.match === "all"} onChange={() => onEdit((m) => mapCondition(m, id, (c) => ({ ...c, match: "all" })))} />{" "}
              {t("builder.matchAll")}
            </label>
            <label className="check">
              <input type="radio" name={`${id}-match`} checked={condition.match === "any"} onChange={() => onEdit((m) => mapCondition(m, id, (c) => ({ ...c, match: "any" })))} />{" "}
              {t("builder.matchAny")}
            </label>
          </fieldset>

          {condition.tests.map((test, i) => (
            <div key={i} className="test-row">
              <div className="test-head">
                <h4>{t("builder.testN", { n: i + 1 })}</h4>
                <button
                  type="button"
                  className="link-button"
                  disabled={condition.tests.length === 1}
                  onClick={() => onEdit((m) => mapCondition(m, id, (c) => ({ ...c, tests: c.tests.filter((_, j) => j !== i) })))}
                >
                  {t("builder.removeTest")}
                </button>
              </div>
              <Field
                name={`${id}-value-${i}`}
                label={t("builder.value")}
                required={false}
                value={test.value}
                error={message(`tests[${i}].value`)}
                onFocus={() => setActive(`tests[${i}].value`)}
                onChange={(e) => setTest(i, { value: e.target.value })}
              />
              <Select
                id={`${id}-operator-${i}`}
                label={t("builder.comparison")}
                value={test.operator}
                options={operators}
                labelOf={(o) => t(`op.${o}` as Key)}
                onChange={(operator) => setTest(i, { operator })}
              />
              {takesValue(test.operator) && (
                <Field
                  name={`${id}-compare-${i}`}
                  label={t("builder.compareTo")}
                  required={false}
                  value={test.compare_to ?? ""}
                  error={message(`tests[${i}].compare_to`)}
                  onFocus={() => setActive(`tests[${i}].compare_to`)}
                  onChange={(e) => setTest(i, { compare_to: e.target.value })}
                />
              )}
            </div>
          ))}
          <button type="button" className="btn btn-small" onClick={() => onEdit((m) => mapCondition(m, id, (c) => ({ ...c, tests: [...c.tests, { value: "", operator: "is" }] })))}>
            {t("builder.addTest")}
          </button>
        </section>
      )}

      <section aria-labelledby="panel-data">
        <h3 id="panel-data">{t("builder.dataBefore")}</h3>
        {keys.length === 0 ? (
          <p className="muted">{t("builder.noKeys")}</p>
        ) : (
          <>
            <p className="muted">{t("builder.pickField")}</p>
            <ul className="key-list">
              {keys.map((k) => (
                <li key={k.path}>
                  <button type="button" className="key" disabled={!active} onClick={() => insert(k.path)}>
                    <code>{`{{ ${k.path} }}`}</code> <span className="muted">{k.type}</span>
                  </button>
                </li>
              ))}
            </ul>
          </>
        )}
      </section>

      <div className="side-actions">
        {!condition && (
          <button type="button" className="btn btn-small" onClick={onChangeOp}>
            {t("builder.change")}
          </button>
        )}
        {!isTrigger && (
          <button type="button" className="btn btn-small btn-danger" onClick={onRemove}>
            {t("builder.remove")}
          </button>
        )}
      </div>
    </aside>
  );
}

// ParamField is one parameter, shaped by the catalogue: options as a list, integers as numbers, lists one per line.
function ParamField({
  id,
  spec,
  value,
  error,
  onChange,
  onFocus,
}: {
  id: string;
  spec: FieldSpec;
  value: unknown;
  error?: string;
  onChange: (value: unknown) => void;
  onFocus: () => void;
}) {
  const { t } = useT();
  const hint = spec.required ? t("builder.required") : undefined;
  const label = spec.name;
  if (spec.options?.length)
    return (
      <Select
        id={id}
        label={label}
        value={typeof value === "string" ? value : ""}
        options={spec.options}
        labelOf={(o) => (spec.name === "unit" && hasKey(`unit.${o}`) ? t(`unit.${o}` as Key) : o)}
        onChange={onChange}
        onFocus={onFocus}
        hint={hint}
        error={error}
      />
    );
  if (spec.type === "list of strings")
    return (
      <div className="field">
        <label htmlFor={id}>{label}</label>
        <textarea
          id={id}
          rows={3}
          value={Array.isArray(value) ? value.join("\n") : ""}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? `${id}-error` : undefined}
          onFocus={onFocus}
          onChange={(e) => onChange(e.target.value.split("\n"))}
        />
        <small className="field-hint">{hint ? `${hint} · ${t("builder.oneLine")}` : t("builder.oneLine")}</small>
        {error && (
          <span id={`${id}-error`} role="alert" className="field-error">
            {error}
          </span>
        )}
      </div>
    );
  const integer = spec.type === "integer";
  return (
    <Field
      name={id}
      label={label}
      type={integer ? "number" : "text"}
      required={false}
      hint={hint}
      error={error}
      value={value === undefined ? "" : String(value)}
      onFocus={onFocus}
      onChange={(e) => {
        const text = e.target.value;
        onChange(integer && text.trim() !== "" && Number.isFinite(Number(text)) ? Number(text) : text);
      }}
    />
  );
}

// Select is a labelled list of options, with its hint and error linked to it.
function Select({
  id,
  label,
  value,
  options,
  labelOf = (o) => o,
  onChange,
  onFocus,
  hint,
  error,
}: {
  id: string;
  label: string;
  value: string;
  options: readonly string[];
  labelOf?: (o: string) => string;
  onChange: (value: string) => void;
  onFocus?: () => void;
  hint?: string;
  error?: string;
}) {
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <select
        id={id}
        value={value}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        onFocus={onFocus}
        onChange={(e) => onChange(e.target.value)}
      >
        <option value="">—</option>
        {options.map((o) => (
          <option key={o} value={o}>
            {labelOf(o)}
          </option>
        ))}
      </select>
      {hint && <small className="field-hint">{hint}</small>}
      {error && (
        <span id={`${id}-error`} role="alert" className="field-error">
          {error}
        </span>
      )}
    </div>
  );
}
