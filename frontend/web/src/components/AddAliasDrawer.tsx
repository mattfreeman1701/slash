import classnames from "classnames";
import { sortBy } from "lodash-es";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Sheet, SheetBody, SheetContent, SheetFooter, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import useLoading from "@/hooks/useLoading";
import { useShortcutStore, useUserStore } from "@/stores";
import { Role } from "@/types/proto/api/v1/user_service";

interface Props {
  keyword: string;
  headerContent?: React.ReactNode;
  onClose: () => void;
  onConfirm: () => void;
}

// AddAliasDrawer adds a keyword to a shortcut that already exists.
const AddAliasDrawer: React.FC<Props> = (props: Props) => {
  const { keyword, headerContent, onClose, onConfirm } = props;
  const { t } = useTranslation();
  const shortcutStore = useShortcutStore();
  const currentUser = useUserStore().getCurrentUser();
  const [search, setSearch] = useState<string>("");
  const [selectedId, setSelectedId] = useState<number>();
  const loadingState = useLoading(true);
  const requestState = useLoading(false);

  useEffect(() => {
    (async () => {
      try {
        await shortcutStore.fetchShortcutList();
      } catch (error: any) {
        console.error(error);
        toast.error(error.details || "An error occurred");
      }
      loadingState.setFinish();
    })();
  }, []);

  // Only shortcuts this user may edit can take the alias.
  const query = search.toLowerCase();
  const matches = sortBy(
    shortcutStore
      .getShortcutList()
      .filter((shortcut) => currentUser.role === Role.ADMIN || shortcut.creatorId === currentUser.id)
      .filter((shortcut) =>
        [shortcut.name, shortcut.title, shortcut.link, ...shortcut.aliases].some((value) => value.toLowerCase().includes(query)),
      ),
    "name",
  );

  const handleSaveBtnClick = async () => {
    const target = matches.find((shortcut) => shortcut.id === selectedId);
    if (!target) {
      toast.error("Please choose a shortcut.");
      return;
    }

    try {
      requestState.setLoading();
      await shortcutStore.updateShortcut({ id: target.id, aliases: [...target.aliases, keyword] }, ["aliases"]);
      requestState.setFinish();
      onConfirm();
    } catch (error: any) {
      console.error(error);
      toast.error(error.details || "An error occurred");
      requestState.setFinish();
    }
  };

  return (
    <Sheet open={true} onOpenChange={onClose}>
      <SheetContent className="w-full sm:max-w-md">
        <SheetHeader>
          <SheetTitle>Add Alias</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="space-y-4">
            {headerContent}
            <p className="text-sm text-muted-foreground">
              Choose the shortcut that <span className="font-mono text-foreground">s/{keyword}</span> should open.
            </p>
            <div className="space-y-2">
              <Label htmlFor="alias-search">Shortcut</Label>
              <Input
                id="alias-search"
                type="text"
                placeholder="Search by name, title or link"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <div className="space-y-2">
              {matches.map((shortcut) => (
                <button
                  type="button"
                  key={shortcut.id}
                  aria-pressed={shortcut.id === selectedId}
                  className={classnames(
                    "w-full px-3 py-2 text-left border rounded-lg cursor-pointer hover:bg-accent",
                    shortcut.id === selectedId ? "border-primary bg-accent" : "border-border",
                  )}
                  onClick={() => setSelectedId(shortcut.id)}
                >
                  <span className="block truncate text-foreground">s/{shortcut.name}</span>
                  <span className="block truncate text-sm text-muted-foreground">{shortcut.link}</span>
                </button>
              ))}
              {!loadingState.isLoading && matches.length === 0 && <p className="text-sm text-muted-foreground">No matching shortcuts.</p>}
            </div>
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="outline" onClick={onClose} disabled={requestState.isLoading}>
            {t("common.cancel")}
          </Button>
          <Button onClick={handleSaveBtnClick} disabled={requestState.isLoading || selectedId === undefined}>
            {requestState.isLoading ? "Saving..." : "Add alias"}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
};

export default AddAliasDrawer;
