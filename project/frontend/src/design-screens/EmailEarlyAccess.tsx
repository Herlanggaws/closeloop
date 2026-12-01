export function EmailEarlyAccess() {
  return (
    <>
      <div
        data-pencil-name="Email: Early access invite"
        className="box-border flex h-[900px] w-[1440px] flex-row items-start justify-center gap-[32px] bg-[#F5F5F5] p-[64px_0px]"
      >
        <div
          data-pencil-name="You're in: Saidloop Indie free for 3 months"
          className="box-border flex h-fit w-[600px] shrink-0 flex-col items-start justify-start gap-0 rounded-[12px] bg-[#FFFFFF] [box-shadow:0px_4px_12px_#1717170F] [outline:1px_solid_#17171714] [outline-offset:-0.5px]"
        >
          <div
            data-pencil-name="Mail Header"
            className="box-border flex h-[63.5px] w-[600px] shrink-0 flex-col items-start justify-start gap-[4px] bg-[#FAFAFA] p-[14px_24px] [border-width:0px_0px_1px_0px] [border-style:solid] [border-color:#17171714]"
          >
            <div className="box-border text-left font-ds-ui text-[14px] font-semibold whitespace-nowrap text-[#171717]">
              You&apos;re in: Saidloop Indie free for 3 months
            </div>
            <div className="box-border text-left font-ds-ui text-[12px] font-normal whitespace-nowrap text-[#A3A3A3]">
              Saidloop &lt;updates@saidloop.dev&gt;
            </div>
          </div>
          <div
            data-pencil-name="Body"
            className="box-border flex h-fit w-full shrink-0 flex-col items-start justify-start gap-[20px] p-[32px_40px]"
          >
            <div className="box-border flex h-fit w-fit shrink-0 flex-row items-center justify-start gap-[8px]">
              <div className="box-border flex h-[28px] w-[28px] shrink-0 flex-row items-center justify-center rounded-[8px] bg-[#F59E0B]">
                <div className="box-border text-left font-[Nunito,system-ui,sans-serif] text-[15px] font-extrabold whitespace-nowrap text-[#FFFFFF]">
                  S
                </div>
              </div>
              <div className="box-border text-left font-[Nunito,system-ui,sans-serif] text-[17px] font-extrabold whitespace-nowrap text-[#3B2F2F]">
                Saidloop
              </div>
            </div>
            <div className="box-border text-left font-ds-sans text-[26px] font-medium tracking-[-0.5px] whitespace-nowrap text-[#171717]">
              Hi Rina, you&apos;re in.
            </div>
            <div className="box-border w-full text-left font-ds-ui text-[15px] leading-[24px] font-normal text-[#737373]">
              As one of the first 50 waitlist builders, you get Saidloop Indie free for 3 months.
            </div>
            <div className="box-border w-full text-left font-ds-ui text-[13px] leading-[20px] font-normal text-[#A3A3A3]">
              Your code
            </div>
            <div className="box-border text-left font-mono text-[22px] font-semibold tracking-[1px] text-[#171717]">
              ••••••
            </div>
            <div className="inline-flex h-10 items-center rounded-lg bg-[#171717] px-4 font-ds-sans text-[14px] font-medium text-white">
              Claim Indie free for 3 months
            </div>
            <div className="box-border w-full text-left font-ds-ui text-[13px] leading-[21px] font-normal text-[#A3A3A3]">
              After 3 months it becomes $15/month. Cancel anytime.
            </div>
          </div>
          <div
            data-pencil-name="Footer"
            className="box-border flex h-fit w-[600px] shrink-0 flex-col items-start justify-start gap-[6px] p-[18px_40px] [border-width:1px_0px_0px_0px] [border-style:solid] [border-color:#17171714]"
          >
            <div className="box-border w-full text-left font-ds-ui text-[12px] leading-[18px] font-normal text-[#A3A3A3]">
              You&apos;re getting this because you joined the Saidloop waitlist.
            </div>
            <div className="box-border text-left font-ds-ui text-[12px] font-normal whitespace-nowrap text-[#A3A3A3]">
              Sent with Saidloop
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
