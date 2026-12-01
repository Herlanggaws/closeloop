import type { Metadata } from "next";
import { DesignFrame } from "@/components/DesignFrame";
import { EmailEarlyAccess } from "@/design-screens/EmailEarlyAccess";

export const metadata: Metadata = {
  title: "Email · Early access · Saidloop",
};

export default function Page() {
  return (
    <DesignFrame>
      <EmailEarlyAccess />
    </DesignFrame>
  );
}
