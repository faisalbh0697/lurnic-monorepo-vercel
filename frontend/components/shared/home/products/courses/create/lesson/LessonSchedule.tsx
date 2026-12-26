import ToggleSwitch from "@/components/ui/ToggleSwitch";
import React from "react";
import { Menu, MenuButton, MenuItems } from "@headlessui/react";
import DatePicker from "react-datepicker";
import { HiOutlineCalendar } from "react-icons/hi";
import Checkbox from "@/components/ui/Checkbox";
import { Controller, UseFormReturn } from "react-hook-form";
import { TCourseLessonSchema } from "@/schema/course.schema";
import ScheduleTimeField from "../ScheduleTimeField";
import { parseScheduleDateLocal, toScheduleDateYMD } from "@/lib/helpers";

export default function LessonSchedule({
  formMethods,
}: {
  formMethods: UseFormReturn<TCourseLessonSchema>;
}) {
  const isSchedule = formMethods.watch("is_scheduled");
  const date = formMethods.watch("schedule_date");

  const selectedDate = parseScheduleDateLocal(date);

  // Format for UI
  const formattedDate = selectedDate
    ? selectedDate.toLocaleDateString(undefined, {
        year: "numeric",
        month: "short",
        day: "numeric",
      })
    : "Select date";

  return (
    <div className="border border-gray-300 rounded-md bg-white">
      <div className="flex items-center justify-between p-2.5">
        <span className="text-sm">Schedule</span>
        <Controller
          control={formMethods.control}
          name="is_scheduled"
          render={({ field: { value, onChange } }) => (
            <ToggleSwitch checked={value} onChange={onChange} />
          )}
        />
      </div>

      {isSchedule && (
        <div className="p-2.5">
          <div className="border flex items-center rounded-md">
            {/* DATE PICKER */}
            <Menu>
              <MenuButton className="w-full flex items-center justify-center gap-2 text-sm py-2">
                <HiOutlineCalendar size={18} className="text-gray-500" />
                {formattedDate}
              </MenuButton>

              <MenuItems
                transition
                anchor="bottom start"
                className="origin-top-left rounded-xl p-1 transition duration-100 ease-out [--anchor-gap:var(--spacing-1)] focus:outline-none data-[closed]:scale-95 data-[closed]:opacity-0"
              >
                <Controller
                  control={formMethods.control}
                  name="schedule_date"
                  render={({ field: { onChange, value } }) => (
                    <DatePicker
                      selected={parseScheduleDateLocal(value)}
                      inline
                      onChange={(d) => {
                        if (!d) return;
                        onChange(toScheduleDateYMD(d));
                      }}
                    />
                  )}
                />
              </MenuItems>
            </Menu>

            <div className="w-px h-9 bg-gray-300" />

            <ScheduleTimeField
              control={formMethods.control}
              name="schedule_time"
            />
          </div>

          {/* SHOW COMING SOON */}
          <Controller
            control={formMethods.control}
            name="show_comming_soon"
            render={({ field: { value, onChange } }) => (
              <div className="flex items-start gap-2 mt-2">
                <span className="pt-0.5">
                  <Checkbox id="show" checked={value} onChange={onChange} />
                </span>
                <label
                  htmlFor="show"
                  className="text-sm font-medium text-gray-500"
                >
                  Show coming soon in course list & details page
                </label>
              </div>
            )}
          />
        </div>
      )}
    </div>
  );
}
