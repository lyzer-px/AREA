"use client";

import { useState } from "react";
import { earlier, mapCondition, mapStep, stepOf, takesValue, operators, type Model, type Test } from "../lib/builder";
import { lookupOp, type Catalogue, type FieldSpec } from "../lib/catalogue";
import { hasKey, type Key } from "../lib/i18n";
import { useT } from "../lib/lang";
import { fieldLabel, fieldProblem, issueMessage } from "../lib/messages";
import { ServiceTile } from "./builder-picker";
import { GripIcon } from "./icons";

type Issue = { node?: string; field?: string; error?: string; key?: string };

const typeWord: Record<string, Key> = { string: "builder.typeText", integer: "builder.typeNumber", "list of strings": "builder.typeList" };

// Panel edits one node, in a window over the canvas (SCR-09): on the left the data of the earlier nodes, in the middle
// the parameters (or the condition's tests), on the right the settings. A key is dragged into a field, or clicked
// (or Enter) to insert `{{ node.key }}` in the field that last had the focus.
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
  const mine = issues.filter((i) => i.node === id);
  const message = (field: string) => {
    const hit = mine.find((i) => (i.field ?? "") === field);
    if (!hit) return undefined;
    return hit.error ? issueMessage(t, hit.error) : fieldProblem(t, hit);
  };
  const c = model.condition;
  const inBranch = !!c && (c.then.some((s) => s.id === id) || c.else.some((s) => s.id === id));
  const groups = earlier(model, id).map((s) => {
    const kind = s.id === model.trigger?.id ? "trigger" : "reaction";
    const op = lookupOp(catalogue, s.service, s.op, kind);
    const name = catalogue?.services.find((x) => x.id === s.service)?.name ?? s.service;
    return { step: s, kind, name, op: op?.name ?? s.op, keys: (op?.publishes ?? []).map((k) => ({ path: `${s.id}.${k.key}`, type: k.type })) };
  });

  const setField = (name: string, value: unknown) => onEdit((m) => mapStep(m, id, (s) => ({ ...s, fields: { ...s.fields, [name]: value } })));
  const setTest = (i: number, patch: Partial<Test>) =>
    onEdit((m) => mapCondition(m, id, (cond) => ({ ...cond, tests: cond.tests.map((test, j) => (j === i ? { ...test, ...patch } : test)) })));

  const step = stepOf(model, id);
  const condition = c?.id === id ? c : undefined;
  const isTrigger = model.trigger?.id === id;
  const op = step && lookupOp(catalogue, step.service, step.op, isTrigger ? "trigger" : "reaction");
  const service = catalogue?.services.find((s) => s.id === step?.service);
  const title = condition ? t("builder.condition") : [service?.name ?? t("builder.chooseService"), op?.name].filter(Boolean).join(" · ");

  // insert puts a key in the field that last had the focus, at its end. That field is a parameter or a test's value.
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
    <div className="panel-scrim" onPointerDown={(e) => e.target === e.currentTarget && onClose()}>
      <div
        className="panel"
        role="dialog"
        aria-modal="true"
        aria-labelledby="panel-title"
        onKeyDown={(e) => {
          if (e.key === "Escape") onClose();
        }}
      >
        <header className="panel-head">
          <button type="button" className="panel-back" onClick={onClose}>
            <span aria-hidden="true">←</span> {t("builder.backToCanvas")}
          </button>
          <ServiceTile id={condition ? "condition" : (step?.service ?? "")} name={service?.name} className="panel-tile" />
          <h2 id="panel-title">{title}</h2>
          <span className="panel-kind">{condition ? `${t("builder.then")} / ${t("builder.else")}` : isTrigger ? t("builder.kindAction") : t("builder.kindReaction")}</span>
          {!condition && (
            <button type="button" className="link-button panel-change" onClick={onChangeOp}>
              {t("builder.change")}
            </button>
          )}
          {mine.length > 0 && (
            <span className="pill pill-danger panel-problems">
              <span aria-hidden="true">✕</span> {t(mine.length === 1 ? "builder.oneProblem" : "builder.nProblems", { n: mine.length })}
            </span>
          )}
          <button type="button" className="side-close" aria-label={t("common.close")} onClick={onClose}>
            ×
          </button>
        </header>

        <div className="panel-cols">
          <section className="panel-data" aria-labelledby="panel-data">
            <h3 id="panel-data">{t("builder.dataBefore")}</h3>
            {groups.length === 0 ? (
              <p className="muted">{t("builder.noKeys")}</p>
            ) : (
              <p className="muted">{t("builder.pickField")}</p>
            )}
            {groups.map((g) => (
              <div key={g.step.id} className="data-group">
                <h4>
                  <ServiceTile id={g.step.service} name={g.name} />
                  <span>
                    {g.name} · {g.op}
                  </span>
                  {g.kind === "trigger" && <span className="muted">{t("builder.kindTrigger")}</span>}
                </h4>
                {g.keys.length === 0 ? (
                  <p className="muted">{t("builder.noData")}</p>
                ) : (
                  <ul className="key-list">
                    {g.keys.map((k) => (
                      <li key={k.path}>
                        <button
                          type="button"
                          className="key"
                          draggable
                          onDragStart={(e) => e.dataTransfer.setData("text/plain", `{{ ${k.path} }}`)}
                          onMouseDown={(e) => e.preventDefault()}
                          onClick={() => insert(k.path)}
                        >
                          <GripIcon />
                          <code>{k.path}</code>
                          <span className="key-type">{typeWord[k.type] ? t(typeWord[k.type]) : k.type}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            ))}
            {inBranch && (
              <div className="data-group">
                <h4>
                  <ServiceTile id="condition" />
                  <span>{t("builder.condition")}</span>
                </h4>
                <p className="muted">{t("builder.noData")}</p>
              </div>
            )}
          </section>

          <section className="panel-params" aria-labelledby="panel-params">
            <h3 id="panel-params">{t("builder.parameters")}</h3>
            {step && (
              <>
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
              </>
            )}

            {condition && (
              <>
                <fieldset className="match">
                  <legend>{t("builder.passesWhen")}</legend>
                  <div className="match-seg">
                    {(["all", "any"] as const).map((match) => (
                      <label key={match} className={condition.match === match ? "match-on" : undefined}>
                        <input type="radio" name={`${id}-match`} checked={condition.match === match} onChange={() => onEdit((m) => mapCondition(m, id, (x) => ({ ...x, match })))} />{" "}
                        {t(match === "all" ? "builder.matchAll" : "builder.matchAny")}
                      </label>
                    ))}
                  </div>
                </fieldset>

                {condition.tests.map((test, i) => (
                  <div key={i} className="test-row" role="group" aria-label={t("builder.testN", { n: i + 1 })}>
                    <TestInput id={`${id}-value-${i}`} label={t("builder.value")} value={test.value} error={message(`tests[${i}].value`)} mono onFocus={() => setActive(`tests[${i}].value`)} onChange={(value) => setTest(i, { value })} />
                    <div className="field">
                      <label htmlFor={`${id}-operator-${i}`}>{t("builder.operator")}</label>
                      <select id={`${id}-operator-${i}`} value={test.operator} onChange={(e) => setTest(i, { operator: e.target.value })}>
                        {operators.map((o) => (
                          <option key={o} value={o}>
                            {t(`op.${o}` as Key)}
                          </option>
                        ))}
                      </select>
                    </div>
                    <TestInput
                      id={`${id}-compare-${i}`}
                      label={t("builder.compareTo")}
                      value={test.compare_to ?? ""}
                      disabled={!takesValue(test.operator)}
                      error={message(`tests[${i}].compare_to`)}
                      onFocus={() => setActive(`tests[${i}].compare_to`)}
                      onChange={(compare_to) => setTest(i, { compare_to })}
                    />
                    <button
                      type="button"
                      className="test-remove"
                      aria-label={t("builder.removeTest")}
                      disabled={condition.tests.length === 1}
                      onClick={() => onEdit((m) => mapCondition(m, id, (x) => ({ ...x, tests: x.tests.filter((_, j) => j !== i) })))}
                    >
                      ×
                    </button>
                  </div>
                ))}
                <button type="button" className="test-add" onClick={() => onEdit((m) => mapCondition(m, id, (x) => ({ ...x, tests: [...x.tests, { value: "", operator: "is" }] })))}>
                  + {t("builder.addTest")}
                </button>
                <p className="field-hint">{t("builder.operatorsHint")}</p>
              </>
            )}
          </section>

          <section className="panel-settings" aria-labelledby="panel-settings">
            <h3 id="panel-settings">{t("builder.settings")}</h3>
            {step && !isTrigger && (
              <label className="setting">
                <input type="checkbox" checked={step.continueOnFailure} onChange={(e) => onEdit((m) => mapStep(m, id, (s) => ({ ...s, continueOnFailure: e.target.checked })))} />
                <span>
                  <strong>{t("builder.continueOnFailure")}</strong>
                  <span className="muted">{t("builder.continueHint")}</span>
                </span>
              </label>
            )}
            {isTrigger && <p className="muted">{t("builder.noSettings")}</p>}
            {condition && (
              <>
                <p>
                  {/* then and else are the branch names, in bold as on the canvas */}
                  {t("builder.branchesHint").split(/(\{then\}|\{else\})/).map((part, i) =>
                    part === "{then}" || part === "{else}" ? <strong key={i}>{t(part === "{then}" ? "builder.then" : "builder.else")}</strong> : part,
                  )}
                </p>
                <p className="muted">{t("builder.oneCondition")}</p>
              </>
            )}
            {!isTrigger && (
              <button type="button" className="btn panel-remove" onClick={onRemove}>
                {t("builder.remove")}
              </button>
            )}
          </section>
        </div>
      </div>
    </div>
  );
}

// TestInput is a value of a condition's test: a label, an input, its error.
function TestInput({
  id,
  label,
  value,
  error,
  mono,
  disabled,
  onFocus,
  onChange,
}: {
  id: string;
  label: string;
  value: string;
  error?: string;
  mono?: boolean;
  disabled?: boolean;
  onFocus: () => void;
  onChange: (value: string) => void;
}) {
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        className={mono ? "mono" : undefined}
        value={value}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        onFocus={onFocus}
        onChange={(e) => onChange(e.target.value)}
      />
      {error && (
        <span id={`${id}-error`} role="alert" className="field-error">
          {error}
        </span>
      )}
    </div>
  );
}

// ParamField is one parameter, shaped by the catalogue: options as a list, integers as numbers, lists one per line,
// text in a box that takes keys.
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
  const label = fieldLabel(spec.name);
  const describedBy = [`${id}-hint`, error && `${id}-error`].filter(Boolean).join(" ");
  const common = { id, "aria-invalid": error ? true : undefined, "aria-describedby": describedBy, onFocus };
  let control: React.ReactNode;
  let hint: string | undefined;
  if (spec.options?.length) {
    control = (
      <select {...common} value={typeof value === "string" ? value : ""} onChange={(e) => onChange(e.target.value)}>
        <option value="">{t("builder.pick", { field: label.toLowerCase() })}</option>
        {spec.options.map((o) => (
          <option key={o} value={o}>
            {spec.name === "unit" && hasKey(`unit.${o}`) ? t(`unit.${o}` as Key) : o}
          </option>
        ))}
      </select>
    );
  } else if (spec.type === "list of strings") {
    hint = t("builder.oneLine");
    control = <textarea {...common} rows={3} value={Array.isArray(value) ? value.join("\n") : ""} onChange={(e) => onChange(e.target.value.split("\n"))} />;
  } else if (spec.type === "integer") {
    control = (
      <input
        {...common}
        type="number"
        value={value === undefined ? "" : String(value)}
        onChange={(e) => {
          const text = e.target.value;
          onChange(text.trim() !== "" && Number.isFinite(Number(text)) ? Number(text) : text);
        }}
      />
    );
  } else {
    hint = t("builder.defaultHint");
    control = <textarea {...common} rows={4} className="param-text" value={typeof value === "string" ? value : ""} onChange={(e) => onChange(e.target.value)} />;
  }
  return (
    <div className="field param">
      <label htmlFor={id}>
        {label}
        {spec.required && <span className="muted"> {t("builder.requiredMark")}</span>}
      </label>
      {control}
      {error && (
        <span id={`${id}-error`} role="alert" className="field-error">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true" focusable="false">
            <circle cx="12" cy="12" r="9" />
            <path d="M12 7.5v5.5M12 16.5h.01" />
          </svg>
          {error}
        </span>
      )}
      {hint && (
        <small id={`${id}-hint`} className="field-hint">
          {hint}
        </small>
      )}
    </div>
  );
}
