/*
 * The dialog that makes a presenter: describe a person, wait while four
 * pictures are drawn, then choose one and name them. Closing it stops
 * nothing; the presenter's card opens it again.
 */
import { RiUserSmileLine } from "@remixicon/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { Radio as AriaRadio } from "react-aria-components";

import { Button } from "@/components/base/buttons/button";
import { HintText } from "@/components/base/input/hint-text";
import { Input } from "@/components/base/input/input";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { RadioGroup } from "@/components/base/radio/radio";
import { SpinnerGlyph } from "@/components/base/spinner/spinner";
import { Textarea } from "@/components/base/textarea/textarea";
import { refusal } from "@/features/ai/use-agent";
import { chooseVideoPresenter, drawVideoPresenter, type VideoPresenter, videoPresentersKey } from "@/lib/api/videos";
import { cx } from "@/utils/cx";

import { PresenterPicture } from "./presenter-picture";

const LEAST_DESCRIPTION = 10;

interface DialogProps {
  workspace: string;
  /* The presenter so far, none while the person is described. */
  presenter: VideoPresenter | undefined;
  onDrawing: (id: string) => void;
  onChosen: (id: string) => void;
  onDiscard: (id: string) => void;
  discarding: boolean;
  onClose: () => void;
}

function Problem({ children }: { children: string | null }) {
  return children ? (
    <HintText isInvalid role="alert">
      {children}
    </HintText>
  ) : null;
}

/* keep puts a presenter in the list the page shows, in place of its older self. */
function useKeep(workspace: string) {
  const client = useQueryClient();

  return (presenter: VideoPresenter) =>
    client.setQueryData<VideoPresenter[]>(videoPresentersKey(workspace), (list = []) =>
      list.some((each) => each.id === presenter.id)
        ? list.map((each) => (each.id === presenter.id ? presenter : each))
        : [...list, presenter],
    );
}

function Describe({ workspace, presenter, onDrawing, onClose }: DialogProps) {
  const keep = useKeep(workspace);
  const [description, setDescription] = useState(presenter?.description ?? "");
  const draw = useMutation({
    mutationFn: () => drawVideoPresenter(workspace, description.trim()),
    onSuccess: (drawing) => {
      keep(drawing);
      onDrawing(drawing.id);
    },
  });
  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    draw.mutate();
  };

  return (
    <form onSubmit={submit}>
      <ModalHeader
        icon={RiUserSmileLine}
        title="Make your own presenter"
        description="Describe a person and get 4 pictures to choose from. Don't describe a real person."
      />
      <ModalBody className="flex flex-col gap-3">
        <Textarea
          label="What they look like"
          placeholder="A woman in her forties with short grey hair and round glasses, friendly and calm"
          hint="Age, hair and expression help most. Clothes change with every video."
          rows={4}
          maxLength={600}
          autoFocus
          value={description}
          onChange={setDescription}
        />
        <Problem>{draw.error ? refusal(draw.error, "The drawing didn't start. Try again.") : null}</Problem>
      </ModalBody>
      <ModalFooter className="mt-6">
        <Button variant="secondary" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" loading={draw.isPending} disabled={description.trim().length < LEAST_DESCRIPTION}>
          Draw 4 pictures
        </Button>
      </ModalFooter>
    </form>
  );
}

function Drawing({ onClose }: { onClose: () => void }) {
  return (
    <>
      <ModalHeader
        icon={RiUserSmileLine}
        title="Drawing your presenter"
        description="This takes up to a minute. You can close this and come back."
      />
      <ModalBody className="flex min-h-40 items-center justify-center text-foreground-icon-secondary">
        <SpinnerGlyph size="lg" />
      </ModalBody>
      <ModalFooter className="mt-6">
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
      </ModalFooter>
    </>
  );
}

function Failed({ presenter, onDiscard, discarding, onClose }: DialogProps & { presenter: VideoPresenter }) {
  return (
    <>
      <ModalHeader
        icon={RiUserSmileLine}
        title="No pictures this time"
        description={presenter.failure ?? "The pictures could not be drawn. Try again in a little while."}
      />
      <ModalBody>
        <p className="text-body-regular text-text-secondary">You asked for: {presenter.description}</p>
      </ModalBody>
      <ModalFooter className="mt-6">
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
        <Button loading={discarding} onClick={() => onDiscard(presenter.id)}>
          Remove
        </Button>
      </ModalFooter>
    </>
  );
}

function Choose({
  workspace,
  presenter,
  onChosen,
  onDiscard,
  discarding,
}: DialogProps & { presenter: VideoPresenter }) {
  const keep = useKeep(workspace);
  const [picture, setPicture] = useState<number | null>(null);
  const [name, setName] = useState("");
  const choose = useMutation({
    mutationFn: (choice: { picture: number; name: string }) => chooseVideoPresenter(workspace, presenter.id, choice),
    onSuccess: (chosen) => {
      keep(chosen);
      onChosen(chosen.id);
    },
  });
  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (picture !== null) {
      choose.mutate({ picture, name: name.trim() });
    }
  };

  return (
    <form onSubmit={submit}>
      <ModalHeader
        icon={RiUserSmileLine}
        title="Choose your presenter"
        description="Pick a picture and give them a name."
      />
      <ModalBody className="mt-4 flex flex-col gap-4">
        <RadioGroup
          aria-label="Pictures"
          value={picture === null ? null : String(picture)}
          onChange={(value) => setPicture(Number(value))}
          orientation="horizontal"
          className="grid grid-cols-2 gap-3"
        >
          {Array.from({ length: presenter.pictures }, (_, each) => (
            <AriaRadio
              // biome-ignore lint/suspicious/noArrayIndexKey: a picture is known by its number.
              key={each}
              value={String(each)}
              aria-label={`Picture ${each + 1}`}
              className={cx(
                "block aspect-video cursor-pointer overflow-hidden rounded-xl outline-none ring-1 ring-border-button-default",
                "data-[selected]:ring-2 data-[selected]:ring-border-focus-ring data-[selected]:ring-offset-2",
                "data-[focus-visible]:ring-2 data-[focus-visible]:ring-border-focus-ring",
              )}
            >
              <PresenterPicture workspace={workspace} presenter={presenter.id} picture={each} />
            </AriaRadio>
          ))}
        </RadioGroup>
        <Input label="Name" placeholder="Nora" maxLength={40} value={name} onChange={setName} />
        <Problem>{choose.error ? refusal(choose.error, "That wasn't saved. Try again.") : null}</Problem>
      </ModalBody>
      <ModalFooter className="mt-6">
        <Button variant="secondary" loading={discarding} onClick={() => onDiscard(presenter.id)}>
          Discard all
        </Button>
        <Button type="submit" loading={choose.isPending} disabled={picture === null || name.trim() === ""}>
          Use this presenter
        </Button>
      </ModalFooter>
    </form>
  );
}

function Stage(props: DialogProps) {
  const { presenter } = props;
  switch (presenter?.status) {
    case "drawing":
      return <Drawing onClose={props.onClose} />;
    case "failed":
      return <Failed {...props} presenter={presenter} />;
    case "choosing":
      return <Choose {...props} presenter={presenter} />;
    default:
      return <Describe {...props} />;
  }
}

export function PresenterDialog(props: DialogProps) {
  return (
    <Modal
      size={props.presenter?.status === "choosing" ? "lg" : "md"}
      isOpen
      onOpenChange={(open) => !open && props.onClose()}
    >
      <Stage {...props} />
    </Modal>
  );
}
