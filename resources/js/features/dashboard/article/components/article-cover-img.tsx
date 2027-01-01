import { useEffect, useState } from "react";
import { mediaURL } from "@/lib/api";

interface ArticleCoverProps {
  src?: string | null;
  alt?: string;
  className?: string;
}

const DEFAULT_COVER = "/images/default-article-cover.png";

export function ArticleCover({
  src,
  alt = "Article cover",
  className,
}: ArticleCoverProps) {
  const imageSrc = src?.trim() ? mediaURL(src) : "";

  const [currentSrc, setCurrentSrc] = useState(imageSrc || DEFAULT_COVER);

  useEffect(() => {
    setCurrentSrc(imageSrc || DEFAULT_COVER);
  }, [imageSrc]);

  return (
    <img
      src={currentSrc}
      alt={alt}
      className={className}
      onError={() => {
        if (currentSrc !== DEFAULT_COVER) {
          setCurrentSrc(DEFAULT_COVER);
        }
      }}
    />
  );
}
