import ConnectStrava from "./ConnectStrava";

interface Props {
  available: boolean;
  connecting: boolean;
  onConnect: () => void;
}
export default function DisconnectedStrava(props: Props) {
  return (
    <ConnectStrava
      available={props.available}
      pending={props.connecting}
      onConnect={props.onConnect}
    />
  );
}
