import darkLogo from "@/assets/dark.svg";
import lightLogo from "@/assets/light.svg";

export default function Logo() {
  return (
    <>
      <img src={lightLogo} alt="Nagare" className="h-7 w-auto dark:hidden" />
      <img
        src={darkLogo}
        alt="Nagare"
        className="hidden h-7 w-auto dark:block"
      />
    </>
  );
}
