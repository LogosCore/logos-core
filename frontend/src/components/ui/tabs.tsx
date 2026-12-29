import { createContext, useContext } from "react";
import { Tabs as TabsPrimitive } from "@base-ui/react/tabs";

import { cn } from "@/lib/utils";

type TabsSize = "default" | "sm";

const TabsSizeContext = createContext<TabsSize>("default");

function Tabs({ className, ...props }: TabsPrimitive.Root.Props) {
  return (
    <TabsPrimitive.Root
      data-slot="tabs"
      className={cn("flex flex-col gap-2", className)}
      {...props}
    />
  );
}

function TabsList({
  className,
  size = "default",
  ...props
}: TabsPrimitive.List.Props & { size?: TabsSize }) {
  return (
    <TabsSizeContext value={size}>
      <TabsPrimitive.List
        data-slot="tabs-list"
        data-size={size}
        className={cn(
          "inline-flex w-fit items-center justify-center bg-muted p-0.5 text-muted-foreground",
          size === "sm" ? "h-7 rounded-md" : "h-8 rounded-lg",
          className,
        )}
        {...props}
      />
    </TabsSizeContext>
  );
}

function TabsTrigger({
  className,
  size,
  ...props
}: TabsPrimitive.Tab.Props & { size?: TabsSize }) {
  const inheritedSize = useContext(TabsSizeContext);
  const resolvedSize = size ?? inheritedSize;

  return (
    <TabsPrimitive.Tab
      data-slot="tabs-trigger"
      className={cn(
        "inline-flex h-full items-center justify-center gap-1.5 font-medium whitespace-nowrap text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 data-active:bg-background data-active:text-foreground data-active:shadow-xs",
        resolvedSize === "sm"
          ? "rounded-sm px-2 text-xs"
          : "rounded-md px-2.5 text-sm",
        className,
      )}
      {...props}
    />
  );
}

function TabsContent({ className, ...props }: TabsPrimitive.Panel.Props) {
  return (
    <TabsPrimitive.Panel
      data-slot="tabs-content"
      className={cn("flex-1 outline-none", className)}
      {...props}
    />
  );
}

export { Tabs, TabsList, TabsTrigger, TabsContent };
