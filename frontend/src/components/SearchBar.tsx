import { Input } from "@/components/ui/input";
import { Search } from "lucide-react";

interface SearchBarProps {
  value: string;
  onChange: (value: string) => void;
  totalCount: number;
}

export function SearchBar({ value, onChange, totalCount }: SearchBarProps) {
  return (
    <div className="flex items-center gap-3 px-4 py-2 border-b border-border">
      <Search className="w-4 h-4 text-muted-foreground shrink-0" />
      <Input
        placeholder="Search tracks..."
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="border-0 bg-transparent shadow-none focus-visible:ring-0 px-0 h-8"
      />
      <span className="text-xs text-muted-foreground shrink-0">
        {totalCount} tracks
      </span>
    </div>
  );
}
