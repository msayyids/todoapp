import { useEffect } from "react";
import { Modal, Form, Input, Select, Switch, DatePicker } from "antd";
import dayjs from "dayjs";


const { TextArea } = Input;

export default function EditTodo({ open, onClose, todo, onSubmit }) {
    const [form] = Form.useForm();

    useEffect(() => {
        if (todo) {
            form.setFieldsValue({
                title: todo.title,
                description: todo.description,
                completed: todo.completed,
                priority: todo.priority,
                categoryId: todo.categoryId,
                dueDate: todo.dueDate ? dayjs(todo.dueDate) : null,
            });
        }
    }, [todo]);

    const handleFinish = (values) => {
        onSubmit(values); // kirim ke parent
        onClose();        // tutup modal
    };

    return (
        <Modal
            title="Edit Todo"
            open={open}
            onOk={() => form.submit()}
            onCancel={onClose}
            okText="Save Changes"
        >
            <Form layout="vertical" form={form} onFinish={handleFinish}>
                <Form.Item name="title" label="Title">
                    <Input />
                </Form.Item>

                <Form.Item name="description" label="Description">
                    <TextArea rows={3} />
                </Form.Item>

                <Form.Item
                    name="completed"
                    label="Completed"
                    valuePropName="checked"
                >
                    <Switch checkedChildren="Completed" unCheckedChildren="Not Completed" />
                </Form.Item>

                <Form.Item name="priority" label="Priority">
                    <Select>
                        <Select.Option value="high">High</Select.Option>
                        <Select.Option value="medium">Medium</Select.Option>
                        <Select.Option value="low">Low</Select.Option>
                    </Select>
                </Form.Item>

                <Form.Item name="categoryId" label="Category ID">
                    <Input type="number" />
                </Form.Item>

                <Form.Item name="dueDate" label="Due Date">
                    <DatePicker showTime />
                </Form.Item>
            </Form>
        </Modal>
    );
}
