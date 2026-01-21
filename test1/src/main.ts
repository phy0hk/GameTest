import { animate } from "animejs";

const object0: HTMLDivElement | null = document.getElementById(
    "object0",
) as HTMLDivElement;
const pos = { x: 0, y: 0 };
let speedModifier = 1;
window.addEventListener("keydown", (e) => {
    switch (e.key.toLowerCase()) {
        case "arrowdown":
            pos.y += 10 * speedModifier;
            speedModifier += 0.1;
            break;
        case "arrowup":
            pos.y -= 10 * speedModifier;
            speedModifier += 0.1;
            break;
        case "arrowleft":
            pos.x -= 10 * speedModifier;
            speedModifier += 0.1;
            break;
        case "arrowright":
            pos.x += 10 * speedModifier;
            speedModifier += 0.1;
            break;
    }
    if (!object0) return;
    animate(object0, {
        duration: 1000,
        delay: 0,
        ...pos,
    });
});
