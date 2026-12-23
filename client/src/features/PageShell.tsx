import type { ReactNode } from "react";
import { Box, Typography } from "@mui/material";

type PageShellProps = {
    title: string
    description?: string
    children?: ReactNode
};

export default function PageShell({
    title, description, children
}: PageShellProps) {
  return (
    <Box
      component="section"
      sx={{
        width: "100%",
        minWidth: 0,
        minHeight: "100%",
        boxSizing: "border-box",
        p: { xs: 2, md: 3 },
      }}
    >
        <Typography
          variant="h5"
          sx={{ fontWeight: 700, color: "text.primary", letterSpacing: "-0.02em" }}
        >
          {title}
        </Typography>
        {description && (
          <Typography color="text.secondary" sx={{ mt: 0.75, maxWidth: 720 }}>
            {description}
          </Typography>
        )}
        {children}
    </Box>
  );
};
