import { Select, type SelectProps } from "@lobehub/ui";

type Choice = string | { label: string; value: string; disabled?: boolean };
type Props = Omit<SelectProps<string>, "onChange" | "options" | "value" | "mode"> & {
  options: readonly Choice[];
  value?: string | null;
  onChange: (value: string) => void;
};

export function SingleSelect({ options, onChange, ...props }: Props) {
  return (
    <Select
      {...props}
      options={options.map((item) => (typeof item === "string" ? { label: item, value: item } : item))}
      onChange={(value) => {
        if (typeof value === "string") onChange(value);
      }}
    />
  );
}
