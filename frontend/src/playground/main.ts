import { mount } from "svelte";
import "../main.css";
import Playground from "./playground.svelte";

mount(Playground, { target: document.getElementById("app")! });
