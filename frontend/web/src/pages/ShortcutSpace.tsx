import { useEffect, useState } from "react";
import { useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { toast } from "sonner";
import AddAliasDrawer from "@/components/AddAliasDrawer";
import CreateShortcutDrawer from "@/components/CreateShortcutDrawer";
import { Button } from "@/components/ui/button";
import { saveReturnPath } from "@/helpers/returnPath";
import { isURL } from "@/helpers/utils";
import useNavigateTo from "@/hooks/useNavigateTo";
import { useShortcutStore, useUserStore } from "@/stores";
import { Shortcut } from "@/types/proto/api/v1/shortcut_service";

type CreateMode = "shortcut" | "alias";

const ShortcutSpace = () => {
  const params = useParams();
  const location = useLocation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const shortcutName = params["*"] || "";
  const navigateTo = useNavigateTo();
  const userStore = useUserStore();
  const currentUser = userStore.getCurrentUser();
  const shortcutStore = useShortcutStore();
  const [shortcut, setShortcut] = useState<Shortcut>();
  const [loading, setLoading] = useState(true);
  // The form opens by itself for an unused keyword; undefined once closed.
  const [createMode, setCreateMode] = useState<CreateMode | undefined>("shortcut");
  const needsSignIn = !loading && !shortcut && !currentUser;

  useEffect(() => {
    (async () => {
      try {
        const shortcut = await shortcutStore.fetchShortcutByName(shortcutName);
        setShortcut(shortcut);
      } catch (error: any) {
        console.error(error);
        toast.error(error.details);
      }
      setLoading(false);
    })();
  }, [shortcutName]);

  // Signed out, the keyword may be unused or private: sign in, then come back.
  useEffect(() => {
    if (needsSignIn) {
      saveReturnPath(location.pathname + location.search);
      // Replacing this history entry stops Back from bouncing here again.
      navigate("/auth", { replace: true });
    }
  }, [needsSignIn]);

  if (loading) {
    return null;
  }

  if (!shortcut) {
    if (!currentUser) {
      return null;
    }

    const modeSwitch = (
      <div className="grid grid-cols-2 gap-2">
        <Button
          type="button"
          size="sm"
          variant={createMode === "shortcut" ? "default" : "outline"}
          onClick={() => setCreateMode("shortcut")}
        >
          New shortcut
        </Button>
        <Button type="button" size="sm" variant={createMode === "alias" ? "default" : "outline"} onClick={() => setCreateMode("alias")}>
          Add as alias to…
        </Button>
      </div>
    );

    // If shortcut is not found, prompt user to create it.
    return (
      <>
        <div className="w-full h-[100svh] flex flex-col justify-center items-center p-4">
          <p className="text-xl">
            Shortcut <span className="font-mono">{shortcutName}</span> Not Found.
          </p>
          <div className="mt-4">
            <Button variant="ghost" size="sm" onClick={() => setCreateMode("shortcut")}>
              👉 Click here to create it
            </Button>
          </div>
        </div>
        {createMode === "shortcut" && (
          <CreateShortcutDrawer
            initialShortcut={{ name: shortcutName }}
            headerContent={modeSwitch}
            onClose={() => setCreateMode(undefined)}
            onConfirm={() => navigateTo("/")}
          />
        )}
        {createMode === "alias" && (
          <AddAliasDrawer
            keyword={shortcutName}
            headerContent={modeSwitch}
            onClose={() => setCreateMode(undefined)}
            onConfirm={() => navigateTo("/")}
          />
        )}
      </>
    );
  }

  // If shortcut is a URL, redirect to it directly.
  if (isURL(shortcut.link)) {
    window.document.title = "Redirecting...";
    const url = new URL(shortcut.link);
    searchParams.forEach((value, key) => {
      url.searchParams.append(key, value);
    });
    window.location.href = url.toString();
    return null;
  }

  // Otherwise, render the shortcut link as plain text.
  return <div>{shortcut.link}</div>;
};

export default ShortcutSpace;
