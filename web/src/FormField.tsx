import type { ChangeEvent } from "react";

/*
Поле формы с подписью и сообщением об ошибке — общее для формы владельца и формы гостя.
Ошибка выводится у поля и связывается с ним через aria-describedby и aria-invalid,
по ним написаны браузерные тесты.
*/
type FormFieldProps = {
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  hint?: string;
  multiline?: boolean;
  maxLength?: number;
  type?: "text" | "number" | "email";
  autoComplete?: string;
  min?: number;
  max?: number;
};

export function FormField({
  id,
  label,
  value,
  onChange,
  error,
  hint,
  multiline,
  maxLength,
  type = "text",
  autoComplete,
  min,
  max,
}: FormFieldProps) {
  const controlProps = {
    id,
    name: id,
    value,
    maxLength,
    autoComplete,
    "aria-invalid": error ? true : undefined,
    "aria-describedby": error ? `${id}-error` : hint ? `${id}-hint` : undefined,
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => onChange(event.target.value),
  };
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {multiline ? (
        <textarea {...controlProps} rows={4} />
      ) : (
        <input
          {...controlProps}
          type={type}
          min={type === "number" ? min : undefined}
          max={type === "number" ? max : undefined}
          step={type === "number" ? 1 : undefined}
        />
      )}
      {hint && !error && (
        <p className="hint" id={`${id}-hint`}>
          {hint}
        </p>
      )}
      {error && (
        <p className="field-error" id={`${id}-error`}>
          {error}
        </p>
      )}
    </div>
  );
}
