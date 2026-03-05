import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { useState, useEffect } from "react";
import { GetDuplicates, DeleteTrackFile } from "../../wailsjs/go/main/App";
import { track } from "../../wailsjs/go/models";

interface DuplicateManagerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onChanged: () => void;
}

export function DuplicateManager({
  open,
  onOpenChange,
  onChanged,
}: DuplicateManagerProps) {
  const [groups, setGroups] = useState<track.DuplicateGroup[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (open) {
      loadDuplicates();
    }
  }, [open]);

  async function loadDuplicates() {
    setLoading(true);
    try {
      const result = await GetDuplicates();
      setGroups(result || []);
    } catch (e) {
      console.error(e);
    }
    setLoading(false);
  }

  async function handleDeleteFile(filePath: string) {
    try {
      await DeleteTrackFile(filePath);
      await loadDuplicates();
      onChanged();
    } catch (e) {
      console.error(e);
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl max-h-[80vh]">
        <DialogHeader>
          <DialogTitle>Duplicate Tracks ({groups.length} groups)</DialogTitle>
        </DialogHeader>
        <ScrollArea className="max-h-[60vh]">
          {loading && <p className="text-sm text-muted-foreground">Loading...</p>}
          {!loading && groups.length === 0 && (
            <p className="text-sm text-muted-foreground py-4 text-center">
              No duplicates found.
            </p>
          )}
          <div className="space-y-4">
            {groups.map((g) => (
              <div key={g.AudioHash} className="space-y-1.5">
                <p className="text-xs text-muted-foreground font-mono">
                  {g.AudioHash.substring(0, 12)}...
                </p>
                {g.Files?.map((f: track.TrackFile) => (
                  <div
                    key={f.FilePath}
                    className="flex items-center justify-between gap-2 text-sm pl-2"
                  >
                    <span className="truncate" title={f.FilePath}>
                      {f.FileName}
                    </span>
                    <Button
                      size="sm"
                      variant="ghost"
                      className="text-destructive h-6 text-xs shrink-0"
                      onClick={() => handleDeleteFile(f.FilePath)}
                    >
                      Remove
                    </Button>
                  </div>
                ))}
                <Separator />
              </div>
            ))}
          </div>
        </ScrollArea>
      </DialogContent>
    </Dialog>
  );
}
