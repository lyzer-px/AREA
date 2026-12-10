import type { InputHTMLAttributes } from "react";

type Props = InputHTMLAttributes<HTMLInputElement> & { name: string; label: string; hint?: string; error?: string };

// Field is a labelled input, with its hint and its error linked to it and the error announced.
export default function Field({ name, label, hint, error, ...input }: Props) {
  const describedBy = [hint && `${name}-hint`, error && `${name}-error`].filter(Boolean).join(" ") || undefined;
  return (
    <div>
      <label htmlFor={name}>{label}</label>
      <br />
      <input id={name} name={name} required aria-invalid={error ? true : undefined} aria-describedby={describedBy} {...input} />
      {hint && (
        <>
          <br />
          <small id={`${name}-hint`}>{hint}</small>
        </>
      )}
      {error && (
        <>
          <br />
          <span id={`${name}-error`} role="alert">
            {error}
          </span>
        </>
      )}
    </div>
  );
}
