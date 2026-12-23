import { Button, type ButtonProps } from "@lobehub/ui";
import { useHref, useLinkClickHandler, type To } from "react-router-dom";

export function RouteButton({
  to,
  onClick,
  ...props
}: Omit<ButtonProps, "onClick"> & { to: To; onClick?: () => void }) {
  const href = useHref(to);
  const follow = useLinkClickHandler<HTMLAnchorElement>(to);
  return (
    <Button
      {...props}
      href={href}
      onClick={(event) => {
        onClick?.();
        if (!event.defaultPrevented && event.currentTarget instanceof HTMLAnchorElement)
          follow(event as React.MouseEvent<HTMLAnchorElement>);
      }}
    />
  );
}
