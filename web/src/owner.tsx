import { createRoot } from "react-dom/client";
import { MeetingTypeForm } from "./MeetingTypeForm";

const mount = document.getElementById("meeting-type-form");
if (!mount) {
  throw new Error("В owner.html нет узла #meeting-type-form");
}

createRoot(mount).render(<MeetingTypeForm />);
