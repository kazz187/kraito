import { Slider } from "@/components/ui/slider";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Badge } from "@/components/ui/badge";
import { RatingStars } from "./RatingStars";
import { Separator } from "@/components/ui/separator";
import { X } from "lucide-react";

interface FilterPanelProps {
  bpmRange: [number, number];
  onBpmChange: (range: [number, number]) => void;
  keys: string[];
  availableKeys: string[];
  onKeysChange: (keys: string[]) => void;
  genres: string[];
  availableGenres: string[];
  onGenresChange: (genres: string[]) => void;
  minRating: number;
  onMinRatingChange: (rating: number) => void;
}

export function FilterPanel({
  bpmRange,
  onBpmChange,
  keys,
  availableKeys,
  onKeysChange,
  genres,
  availableGenres,
  onGenresChange,
  minRating,
  onMinRatingChange,
}: FilterPanelProps) {
  return (
    <div className="space-y-4">
      <Separator />
      <div>
        <h4 className="text-xs font-medium text-muted-foreground mb-2">BPM Range</h4>
        <Slider
          min={0}
          max={200}
          step={1}
          value={bpmRange}
          onValueChange={(v) => onBpmChange(v as [number, number])}
          className="mb-1"
        />
        <div className="flex justify-between text-xs text-muted-foreground">
          <span>{bpmRange[0] === 0 ? "Any" : bpmRange[0]}</span>
          <span>{bpmRange[1] === 200 ? "Any" : bpmRange[1]}</span>
        </div>
      </div>

      <div>
        <h4 className="text-xs font-medium text-muted-foreground mb-2">Key</h4>
        <Select
          onValueChange={(v) => {
            if (v && !keys.includes(v)) {
              onKeysChange([...keys, v]);
            }
          }}
        >
          <SelectTrigger className="h-8 text-xs">
            <SelectValue placeholder="Add key..." />
          </SelectTrigger>
          <SelectContent>
            {availableKeys.map((k) => (
              <SelectItem key={k} value={k}>
                {k}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {keys.length > 0 && (
          <div className="flex flex-wrap gap-1 mt-1.5">
            {keys.map((k) => (
              <Badge
                key={k}
                variant="secondary"
                className="text-xs cursor-pointer"
                onClick={() => onKeysChange(keys.filter((x) => x !== k))}
              >
                {k} <X className="w-3 h-3 ml-0.5" />
              </Badge>
            ))}
          </div>
        )}
      </div>

      <div>
        <h4 className="text-xs font-medium text-muted-foreground mb-2">Genre</h4>
        <Select
          onValueChange={(v) => {
            if (v && !genres.includes(v)) {
              onGenresChange([...genres, v]);
            }
          }}
        >
          <SelectTrigger className="h-8 text-xs">
            <SelectValue placeholder="Add genre..." />
          </SelectTrigger>
          <SelectContent>
            {availableGenres.map((g) => (
              <SelectItem key={g} value={g}>
                {g}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {genres.length > 0 && (
          <div className="flex flex-wrap gap-1 mt-1.5">
            {genres.map((g) => (
              <Badge
                key={g}
                variant="secondary"
                className="text-xs cursor-pointer"
                onClick={() => onGenresChange(genres.filter((x) => x !== g))}
              >
                {g} <X className="w-3 h-3 ml-0.5" />
              </Badge>
            ))}
          </div>
        )}
      </div>

      <div>
        <h4 className="text-xs font-medium text-muted-foreground mb-2">Min Rating</h4>
        <RatingStars value={minRating} onChange={onMinRatingChange} />
      </div>
    </div>
  );
}
