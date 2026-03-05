const COLORS = [
  { label: "None", value: "" },
  { label: "Red", value: "#ef4444" },
  { label: "Orange", value: "#f97316" },
  { label: "Yellow", value: "#eab308" },
  { label: "Green", value: "#22c55e" },
  { label: "Blue", value: "#3b82f6" },
  { label: "Purple", value: "#a855f7" },
  { label: "Pink", value: "#ec4899" },
];

interface ColorPickerProps {
  value: string;
  onChange: (color: string) => void;
}

export function ColorPicker({ value, onChange }: ColorPickerProps) {
  return (
    <div className="flex gap-1.5">
      {COLORS.map((c) => (
        <button
          key={c.value}
          onClick={() => onChange(c.value)}
          className={`w-5 h-5 rounded-full border-2 transition-transform hover:scale-110 ${
            value === c.value ? "border-foreground scale-110" : "border-transparent"
          }`}
          style={{
            backgroundColor: c.value || "transparent",
            ...(c.value === "" && {
              background: "linear-gradient(135deg, transparent 45%, #666 45%, #666 55%, transparent 55%)",
            }),
          }}
          title={c.label}
        />
      ))}
    </div>
  );
}
