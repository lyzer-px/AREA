"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import type { components } from "../api/schema";
import { call, errorCode, signedOut, useApi } from "../lib/api";
import type { Key } from "../lib/i18n";
import { useT } from "../lib/lang";
import { issueMessage, message } from "../lib/messages";
import { clockKeys, operators, takesValue, toDocument, units, type MvpForm } from "../lib/mvp-form";
import Field from "./field";
import OnSwitch from "./on-switch";
import RunNow from "./run-now";
import { WorkflowStatus } from "./status";
import { useToast } from "./toast";

type View = components["schemas"]["WorkflowView"];

const keyHints = "{{ clock.time }}, {{ clock.date }}, {{ clock.weekday }}";
// The list leaves out UTC, and may not hold the zone a browser reports or a saved workflow has: both are added.
const timeZones = ["UTC", ...Intl.supportedValuesOf("timeZone")];
const zonesWith = (zone: string) => (timeZones.includes(zone) ? timeZones : [zone, ...timeZones]);

// WorkflowEditor is the fixed MVP form (AREA-312): one fieldset per node. view is the workflow as last saved.
// Saving never fails because the workflow is incomplete: the server stores it with its status and problems (UC-W3).
export default function WorkflowEditor({ initial, view }: { initial: MvpForm; view?: View }) {
  const api = useApi();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { t } = useT();
  const show = useToast();
  const [form, setForm] = useState(initial);
  const [saved, setSaved] = useState(view);
  const set = (change: Partial<MvpForm>) => setForm((f) => ({ ...f, ...change }));

  const save = useMutation({
    mutationFn: (doc: ReturnType<typeof toDocument>) =>
      call(saved ? api.PUT("/workflows/{id}", { params: { path: { id: saved.id } }, body: doc }) : api.POST("/workflows", { body: doc })),
    onSuccess: ({ workflow }, doc) => {
      queryClient.setQueryData(["workflows", workflow.id], { workflow: { ...workflow, definition: doc } });
      if (!saved) router.replace(`/workflows/${workflow.id}`);
      setSaved(workflow);
      show(t("builder.saved"));
      return queryClient.invalidateQueries({ queryKey: ["workflows"], exact: true });
    },
  });

  // The problems of the last save, next to the field of their node.
  const problems = [...(saved?.missing ?? []).filter((i) => !i.service), ...(saved?.errors ?? [])];
  const at = (node: string, field = "") =>
    problems
      .filter((i) => i.node === node && (i.field ?? "") === field)
      .map((i) => issueMessage(t, i.error))
      .join(" ") || undefined;
  const services = (saved?.missing ?? []).filter((i) => i.service);
  const refused = save.isError && !signedOut(save.error);

  return (
    <form
      className="builder"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate(toDocument(form));
      }}
    >
      {refused && (
        <p role="alert" className="banner banner-danger">
          {message(t, errorCode(save.error))}
        </p>
      )}
      {saved && (
        <p role="status" className="builder-status">
          <WorkflowStatus status={saved.status} />
          {services.map((i) => (
            <span key={i.service}>
              {" "}
              <Link href="/services">{t("builder.connect", { service: i.service![0].toUpperCase() + i.service!.slice(1) })}</Link>
            </span>
          ))}
        </p>
      )}

      {/* The only field the browser checks: a save needs a name (UC-W3); the rest may stay empty in a draft. */}
      <Field name="name" label={t("builder.name")} maxLength={100} value={form.name} onChange={(e) => set({ name: e.target.value })} error={at("name")} />

      <fieldset>
        <legend>{t("builder.when")}</legend>
        <Problem text={at("clock")} />
        <Field name="value" label={t("builder.every")} type="number" min={1} step={1} required={false} value={form.value} onChange={(e) => set({ value: e.target.value })} error={at("clock", "value")} />
        <Choice name="unit" label={t("builder.unit")} value={form.unit} options={units} labels={(u) => t(`unit.${u}` as Key)} onChange={(unit) => set({ unit })} error={at("clock", "unit")} />
        <Choice name="time_zone" label={t("builder.timeZone")} value={form.timeZone} options={zonesWith(form.timeZone)} onChange={(timeZone) => set({ timeZone })} error={at("clock", "time_zone")} />
      </fieldset>

      <fieldset>
        <legend>{t("builder.discordThen")}</legend>
        <Problem text={at("first_message")} />
        <Field
          name="first_text"
          label={t("builder.firstMessage")}
          required={false}
          value={form.firstText}
          onChange={(e) => set({ firstText: e.target.value })}
          hint={t("builder.keysHint", { keys: keyHints })}
          error={at("first_message", "text")}
        />
      </fieldset>

      <fieldset>
        <legend>{t("builder.if")}</legend>
        <Problem text={at("check")} />
        <Choice name="key" label={t("builder.the")} value={form.key} options={clockKeys} labels={(k) => t(`clock.${k}` as Key)} onChange={(key) => set({ key })} error={at("check", "tests[0].value")} />
        <Choice name="operator" label={t("builder.comparison")} value={form.operator} options={operators} labels={(o) => t(`op.${o}` as Key)} onChange={(operator) => set({ operator })} />
        {takesValue(form.operator) && (
          <Field
            name="compare_to"
            label={t("builder.value")}
            required={false}
            value={form.compareTo}
            onChange={(e) => set({ compareTo: e.target.value })}
            hint={t("builder.valueHint")}
            error={at("check", "tests[0].compare_to")}
          />
        )}
      </fieldset>

      <fieldset>
        <legend>{t("builder.discordThen")}</legend>
        <Problem text={at("second_message")} />
        <Field
          name="second_text"
          label={t("builder.secondMessage")}
          required={false}
          value={form.secondText}
          onChange={(e) => set({ secondText: e.target.value })}
          hint={t("builder.keysHintSecond", { keys: keyHints })}
          error={at("second_message", "text")}
        />
      </fieldset>

      <div className="actions-row">
        <button type="submit" className="btn btn-primary" disabled={save.isPending}>
          {save.isPending ? t("common.saving") : t("common.save")}
        </button>
        {saved && (
          <>
            <OnSwitch workflow={saved} onToggled={setSaved} />
            <RunNow workflow={saved} />
          </>
        )}
      </div>
    </form>
  );
}

function Problem({ text }: { text?: string }) {
  return text ? (
    <p role="alert" className="field-error">
      {text}
    </p>
  ) : null;
}

type ChoiceProps<T extends string> = {
  name: string;
  label: string;
  value: T;
  options: readonly T[];
  labels?: (o: T) => ReactNode;
  onChange: (value: T) => void;
  error?: string;
};

// Choice is a labelled select, with its error linked to it and announced, as Field is for inputs.
function Choice<T extends string>({ name, label, value, options, labels = (o) => o, onChange, error }: ChoiceProps<T>) {
  return (
    <div className="field">
      <label htmlFor={name}>{label}</label>
      <select
        id={name}
        name={name}
        value={value}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${name}-error` : undefined}
        onChange={(e) => onChange(e.target.value as T)}
      >
        {options.map((o) => (
          <option key={o} value={o}>
            {labels(o)}
          </option>
        ))}
      </select>
      {error && (
        <span id={`${name}-error`} role="alert" className="field-error">
          {error}
        </span>
      )}
    </div>
  );
}
