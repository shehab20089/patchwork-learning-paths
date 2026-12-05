import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";

import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-xl font-bold whitespace-nowrap transition-colors select-none disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        /** The main action of a screen. */
        default: "bg-gold text-ink hover:bg-gold/85",
        outline: "border-2 border-cream/40 bg-transparent text-cream hover:bg-cream/10",
        dashed:
          "border-2 border-dashed border-cream/45 bg-transparent text-cream hover:bg-cream/10",
        /** For cream paper. */
        ink: "bg-ink text-cream hover:bg-ink/85",
        "ink-outline": "border-2 border-ink bg-transparent text-ink hover:bg-ink/10",
        /** For cream paper: an action that cannot be undone. */
        danger: "bg-brick text-cream hover:bg-brick/85",
        mint: "bg-mint text-forest hover:bg-mint/85",
        coach: "border-2 border-lilac bg-lilac/15 text-cream hover:bg-lilac/25",
        ghost: "bg-transparent hover:bg-cream/10",
        link: "bg-transparent underline underline-offset-2 hover:opacity-80",
      },
      size: {
        default: "h-11 px-4 text-[15px]",
        sm: "h-[34px] rounded-[9px] px-3.5 text-sm",
        lg: "h-[50px] rounded-[13px] px-6 text-[17px]",
        xl: "h-[54px] rounded-[14px] px-8 text-lg",
        icon: "size-10 rounded-full",
        "icon-sm": "size-8 rounded-lg",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
);

function Button({
  className,
  variant = "default",
  size = "default",
  asChild = false,
  type,
  ...props
}: React.ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    asChild?: boolean;
  }) {
  const Comp = asChild ? Slot.Root : "button";

  return (
    <Comp
      data-slot="button"
      data-variant={variant}
      data-size={size}
      // A button in a form does not submit it unless it says so.
      type={asChild ? type : (type ?? "button")}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  );
}

export { Button, buttonVariants };
