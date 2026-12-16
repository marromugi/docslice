import { fileIcon } from "./style";
import type { FileIconProps } from "./type";

/** A small picture of a file, told apart by shape and by color. */
export function FileIcon({ shape, className, ...props }: FileIconProps) {
  return (
    <svg viewBox="0 0 20 20" role="img" className={fileIcon({ shape, className })} {...props}>
      {shape === "sheet" ? (
        <>
          <rect x="2.5" y="3.5" width="15" height="13" rx="1.5" />
          <path d="M2.5 7.75h15M2.5 12.25h15M7.5 3.5v13M12.5 3.5v13" />
        </>
      ) : null}
      {shape === "slide" ? (
        <>
          <rect x="1.75" y="3" width="16.5" height="10.5" rx="1" />
          <path d="M5 6.5h7M5 9.75h4.5M10 13.5v3.5M7 17h6" />
        </>
      ) : null}
      {shape === "page" || shape === "text" ? <path d="M5 2.5h6.5L15 6v11.5H5zM11.5 2.5V6H15" /> : null}
      {shape === "text" ? <path d="M7.5 9h5M7.5 11.5h5M7.5 14h3" /> : null}
      {shape === "folder" ? <path d="M2.5 5a1 1 0 0 1 1-1h4l1.5 2h7.5a1 1 0 0 1 1 1v8.5a1 1 0 0 1-1 1h-13a1 1 0 0 1-1-1z" /> : null}
    </svg>
  );
}
