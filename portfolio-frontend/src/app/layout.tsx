import type { Metadata } from "next";
import { Inter } from "next/font/google";
import ThemeProviderWrapper from "@/components/ThemeProviderWrapper";
import { Container, Stack } from "@mui/material";
import LanguageSwitcher from "@/components/LanguageSwitcher";

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-inter",
});

export const metadata: Metadata = {
  title: "Portfolio Tracker",
  description: "Portfolio Investment Tracker Dashboard",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className={inter.variable}>
      <body>
        <ThemeProviderWrapper>
          <Container maxWidth="lg" sx={{ py: 4 }}>
            <Stack direction="row" justifyContent="flex-end" sx={{ mb: 2 }}>
              <LanguageSwitcher />
            </Stack>
            {children}
          </Container>
        </ThemeProviderWrapper>
      </body>
    </html>
  );
}
