import type { GreetingsProps } from "./types";

const Greetings = (props: GreetingsProps) => {
  const { name } = props;

  return <div>Hello, {name}</div>;
};

export { Greetings };
